package tasks_repository

import (
	"context"
	"fmt"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
)

func (r *CachedTaskRepository) GetTasks(
		ctx context.Context,
		limit *int,
		offset *int,
	)([]domain.Task, error){
		tasksDomain, err := r.db.GetTasks(ctx, limit, offset)
		if err !=nil{
			return nil, fmt.Errorf("get tasks in db: %w", err)
		}

		return tasksDomain, nil
	}