package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/MrLaplace19/ToDoList/internal/webui"

	_ "github.com/MrLaplace19/ToDoList/docs"
	core_logger "github.com/MrLaplace19/ToDoList/internal/core/logger"
	core_pgx_pool "github.com/MrLaplace19/ToDoList/internal/core/repository/postgres/pool/pgx"
	core_redis_repository "github.com/MrLaplace19/ToDoList/internal/core/repository/redis"
	core_http_middleware "github.com/MrLaplace19/ToDoList/internal/core/transport/http/middelware"
	core_http_server "github.com/MrLaplace19/ToDoList/internal/core/transport/http/server"
	statistics_postgres_repository "github.com/MrLaplace19/ToDoList/internal/features/statistics/repository/postgres"
	statistics_service "github.com/MrLaplace19/ToDoList/internal/features/statistics/service"
	statistics_transport_http "github.com/MrLaplace19/ToDoList/internal/features/statistics/transport/http"
	tasks_repository "github.com/MrLaplace19/ToDoList/internal/features/tasks/repository"
	tasks_postgres_repository "github.com/MrLaplace19/ToDoList/internal/features/tasks/repository/postgres"
	tasks_redis_repository "github.com/MrLaplace19/ToDoList/internal/features/tasks/repository/redis"
	tasks_service "github.com/MrLaplace19/ToDoList/internal/features/tasks/service"
	tasks_transport_http "github.com/MrLaplace19/ToDoList/internal/features/tasks/transport/http"
	users_repository "github.com/MrLaplace19/ToDoList/internal/features/users/repository"
	users_cache_repository "github.com/MrLaplace19/ToDoList/internal/features/users/repository/cache"
	users_postgres_repository "github.com/MrLaplace19/ToDoList/internal/features/users/repository/postgres"
	users_service "github.com/MrLaplace19/ToDoList/internal/features/users/service"
	users_transport_http "github.com/MrLaplace19/ToDoList/internal/features/users/transport/http"
	"go.uber.org/zap"
)

// @title golang-todoapp
// @version 1.0
// @description restAPI-schema
// @BasePath /api/v1
func main() {

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)

	defer cancel()

	fmt.Println("HELLO TODOAPP")

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())

	if err != nil {
		fmt.Println("FAIL LOGGER", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("initializing to init connection pool")
	pool, err := core_pgx_pool.NewPgxConnectionPool(core_pgx_pool.NewConfigMust(), ctx)
	if err != nil {
		logger.Fatal("failed to init connection pool", zap.Error(err))
	}
	defer pool.Close()

	redisClient := connectRedis(ctx, logger)
	if redisClient != nil {
		defer redisClient.Close()
	}

	usersDB := users_postgres_repository.NewUsersRepository(pool)
	var usersRepository users_service.UsersRepository = usersDB
	tasksDB := tasks_postgres_repository.NewTaskRepository(pool)
	var taskRepository tasks_service.TasksRepository = tasksDB

	if redisClient != nil {
		taskCache := tasks_redis_repository.NewTaskCache(redisClient)
		userCache := users_cache_repository.NewUsersCache(redisClient)
		usersRepository = users_repository.NewCachedUserRepository(usersDB, userCache, taskCache, logger)
		taskRepository = tasks_repository.NewCachedTaskRepository(tasksDB, taskCache, logger)
	}

	logger.Debug("initializing feature", zap.String("feature", "users"))
	usersServices := users_service.NewUserService(usersRepository)
	usersTransportHTTP := users_transport_http.NewUserHttpHandler(usersServices)

	logger.Debug("initializing feature", zap.String("feature", "tasks"))
	taskServices := tasks_service.NewTasksService(taskRepository)
	taskTransportHTTP := tasks_transport_http.NewTasksHTTPHandler(taskServices)

	logger.Debug("initialized feature", zap.String("feature", "statistics"))
	statisticsRepository := statistics_postgres_repository.NewStatisticsRepository(pool)
	statisticsService := statistics_service.NewStatisticsService(statisticsRepository)
	statisticsTransportHTTP := statistics_transport_http.NewStatisticsHTTPHandler(statisticsService)

	logger.Debug("initialized HTTP server")

	httpServer := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.CORS(),
		core_http_middleware.RequestId(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Panic(),
	)
	apiVersionRouterV1 := core_http_server.NewAPIVersion(core_http_server.ApiVersion1)
	apiVersionRouterV1.RegisterRoutes(usersTransportHTTP.Routes()...)
	apiVersionRouterV1.RegisterRoutes(taskTransportHTTP.Routes()...)
	apiVersionRouterV1.RegisterRoutes(statisticsTransportHTTP.Routes()...)

	httpServer.RegisterAPIRouters(
		apiVersionRouterV1,
	)
	httpServer.RegisterSwaggerRoute()
	httpServer.RegisterWebUI(webui.Handler())
	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP server run error", zap.Error(err))
	}
}

func connectRedis(ctx context.Context, logger *core_logger.Logger) *core_redis_repository.RedisClient {
	config, err := core_redis_repository.NewConfig()
	if err != nil {
		logger.Warn("invalid Redis configuration, using PostgreSQL", zap.Error(err))
		return nil
	}
	if config.Host == "" {
		return nil
	}

	client, err := core_redis_repository.NewRedisClient(ctx, config)
	if err != nil {
		logger.Warn("failed to connect to Redis, using PostgreSQL", zap.Error(err))
		return nil
	}

	logger.Debug("redis connected")
	return client
}
