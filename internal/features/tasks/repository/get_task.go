package tasks_repository

import (
	"context"
	"fmt"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
	core_logger "github.com/MrLaplace19/ToDoList/internal/core/logger"
	"go.uber.org/zap"
)

func (r *CachedTaskRepository) GetTask(
	ctx context.Context,
	id int,
) (domain.Task, error) {
	log := core_logger.FromContextOr(ctx, r.log)

	taskDomainFromCache, found, fill, err := r.cache.GetTask(ctx, id)

	if err != nil {
		log.Warn(
			"failed to read task from cache, falling back to PostgreSQL",
			zap.Int("task_id", id),
			zap.Error(err),
		)
	} else if found {
		return taskDomainFromCache, nil
	}

	taskDomainFromDB, err := r.db.GetTask(ctx, id)
	if err != nil {
		return domain.Task{}, fmt.Errorf(
			"get task from db: %w",
			err,
		)
	}

	if fill != nil {
		if err := fill(ctx, taskDomainFromDB); err != nil {
			log.Warn(
				"failed to populate task cache",
				zap.Int("task_id", id),
				zap.Error(err),
			)
		}
	}

	return taskDomainFromDB, nil
}

func (r *CachedTaskRepository) GetTaskForPatch(
	ctx context.Context,
	id int,
) (domain.Task, error) {
	return r.db.GetTask(ctx, id)
}
