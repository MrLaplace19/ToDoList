package users_cache_repository

import core_redis_repository "github.com/MrLaplace19/ToDoList/internal/core/repository/redis"

const (
	userKey = "todoapp:user:%v"
)

type UsersCache struct {
	redisClient *core_redis_repository.RedisClient
}

func NewUsersCache(
	redisClient *core_redis_repository.RedisClient,
) *UsersCache {
	return &UsersCache{
		redisClient: redisClient,
	}
}
