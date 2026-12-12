package core_redis_repository

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	*redis.Client
	optionalTimeOut time.Duration
}

func NewRedisClient(
	ctx context.Context,
	config Config,
) (*RedisClient, error) {
	addr := net.JoinHostPort(config.Host, config.Port)
	client := redis.NewClient(&redis.Options{
		Addr:                  addr,
		DialTimeout:           config.PingTimeOut,
		ContextTimeoutEnabled: true,
		// Replaying generation creation after an invalidation can revive old keys.
		MaxRetries: -1,
	})

	redisClient := RedisClient{
		Client:          client,
		optionalTimeOut: config.PingTimeOut,
	}

	ctx, cancel := context.WithTimeout(ctx, config.PingTimeOut)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		redisClient.Close()
		return nil, fmt.Errorf("ping Redis: %w", err)
	}

	return &redisClient, nil
}

func (r *RedisClient) OptionalTimeOut() time.Duration {
	return r.optionalTimeOut
}
