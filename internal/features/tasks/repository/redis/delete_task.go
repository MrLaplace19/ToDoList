package tasks_cache_repository

import (
	"context"
	"fmt"
)

func (c *TaskCache) DelTask(ctx context.Context, id int) error {
	ctx, cancel := context.WithTimeout(ctx, c.redisClient.OptionalTimeOut())
	defer cancel()

	generation, err := c.redisClient.CacheGeneration(ctx, taskGenerationKey)
	if err != nil {
		return fmt.Errorf("read task cache generation: %w", err)
	}
	return c.redisClient.Del(ctx, fmt.Sprintf(taskKey, generation, id)).Err()
}

// DeleteAll invalidates cached tasks after PostgreSQL cascades a user deletion.
func (c *TaskCache) DeleteAll(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.redisClient.OptionalTimeOut())
	defer cancel()
	return c.redisClient.Del(ctx, taskGenerationKey).Err()
}
