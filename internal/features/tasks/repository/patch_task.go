package tasks_repository

import (
	"context"
	"fmt"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
	core_logger "github.com/MrLaplace19/ToDoList/internal/core/logger"
	"go.uber.org/zap"
)

func (r *CachedTaskRepository) PatchTask(
	ctx context.Context,
	task domain.Task,
	id int,
) (domain.Task, error) {

	log := core_logger.FromContextOr(ctx, r.log)

	taskDomain, err := r.db.PatchTask(ctx, task, id)
	if err != nil {
		return domain.Task{}, fmt.Errorf("patch task in db: %w", err)
	}

	if err := r.cache.DelTask(context.WithoutCancel(ctx), id); err != nil {
		log.Warn(
			"failed to invalidate task cache after update",
			zap.Int("task_id", id),
			zap.Error(err),
		)
	}
	return taskDomain, nil
}
