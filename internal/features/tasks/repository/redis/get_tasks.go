package tasks_cache_repository

import (
	"context"
	"fmt"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
	tasks_repository "github.com/MrLaplace19/ToDoList/internal/features/tasks/repository"
)

func (c *TaskCache) GetTask(
	ctx context.Context,
	id int,
) (domain.Task, bool, func(context.Context, domain.Task) error, error) {
	generation, err := c.redisClient.CacheGeneration(ctx, taskGenerationKey)
	if err != nil {
		return domain.Task{}, false, nil, fmt.Errorf("read task cache generation: %w", err)
	}
	data, fill, err := c.redisClient.ReadCacheEntry(ctx, fmt.Sprintf(taskKey, generation, id))
	if err != nil {
		return domain.Task{}, false, nil, fmt.Errorf("read task from Redis: %w", err)
	}
	if fill != nil {
		return domain.Task{}, false, func(ctx context.Context, task domain.Task) error {
			data, err := tasks_repository.ByteFromModel(tasks_repository.TaskModelFromDomain(task))
			if err != nil {
				return err
			}
			return fill(ctx, data)
		}, nil
	}
	if data == nil {
		return domain.Task{}, false, nil, nil
	}

	model, err := tasks_repository.ModelFromByte(data...)
	if err != nil {
		return domain.Task{}, false, nil, fmt.Errorf("decode task from Redis: %w", err)
	}
	return tasks_repository.TaskDomainFromModel(*model), true, nil, nil
}
