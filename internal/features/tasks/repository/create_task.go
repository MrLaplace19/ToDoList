package tasks_repository

import (
	"context"
	"fmt"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
)

func (r *CachedTaskRepository) CreateTask(
		ctx context.Context,
		task domain.Task,
	) (domain.Task, error){
		taskDomain, err := r.db.CreateTask(ctx, task)
		if err != nil {
			return domain.Task{}, fmt.Errorf(
				"get task from db: %w",
				err,
			)
		}

		return taskDomain, nil
	}