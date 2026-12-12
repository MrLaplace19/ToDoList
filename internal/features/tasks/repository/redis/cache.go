package tasks_cache_repository

import core_redis_repository "github.com/MrLaplace19/ToDoList/internal/core/repository/redis"

const (
	taskGenerationKey = "todoapp:tasks:generation"
	taskKey           = "todoapp:task:%s:%d"
)

type TaskCache struct {
	redisClient *core_redis_repository.RedisClient
}

func NewTaskCache(
	redisClient *core_redis_repository.RedisClient,
) *TaskCache {
	return &TaskCache{
		redisClient: redisClient,
	}
}
