package tasks_repository

import (
	"context"
	"fmt"

	core_logger "github.com/MrLaplace19/ToDoList/internal/core/logger"
	"go.uber.org/zap"
)

func (r *CachedTaskRepository) DeleteTask(
	ctx context.Context,
	id int,
) error {
	log := core_logger.FromContextOr(ctx, r.log)
	if err := r.db.DeleteTask(ctx, id); err != nil {
		return fmt.Errorf("delete task in db: %w", err)
	}
	if err := r.cache.DelTask(context.WithoutCancel(ctx), id); err != nil {
		log.Warn(
			"failed to invalidate task cache after deletion",
			zap.Int("task_id", id),
			zap.Error(err),
		)
	}
	return nil
}
