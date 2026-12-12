package tasks_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
	core_errors "github.com/MrLaplace19/ToDoList/internal/core/errors"
	core_postgres_pool "github.com/MrLaplace19/ToDoList/internal/core/repository/postgres/pool"
	tasks_repository "github.com/MrLaplace19/ToDoList/internal/features/tasks/repository"
)

func (r *TasksRepository) CreateTask(
		ctx context.Context,
		task domain.Task,
	) (domain.Task, error){
		ctx, cancel := context.WithTimeout(ctx, r.pool.OptionalTimeOut())
		defer cancel()

		query := `
		INSERT INTO todoapp.tasks (title, description, completed, created_at, completed_at, author_id)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING 
			id,
			version,
			title,
			description,
			created_at,
			completed,
			completed_at,
			author_id;
		`

		row := r.pool.QueryRow(
			ctx,
			query,
			task.Title,
			task.Description,
			task.Completed,
			task.CreatedAt,
			task.CompletedAt,
			task.AuthorUserID,
		)

		var taskModel tasks_repository.TaskModel

		err := row.Scan(
			&taskModel.ID,
			&taskModel.Version,
			&taskModel.Title,
			&taskModel.Description,
			&taskModel.CreatedAt,
			&taskModel.Completed,
			&taskModel.CompletedAt,
			&taskModel.AuthorUserID,
		)

		if err !=nil {
			if errors.Is(err, core_postgres_pool.ErrViolatesForeignKey){
				return domain.Task{}, fmt.Errorf(
					"%v: user with id='%d' : %w",
					err,
					task.AuthorUserID,
					core_errors.ErrNotFound,
				)
			}

			return domain.Task{}, fmt.Errorf(
				"scan error: %w", 
				err,
			)
		}

		domainTask := domain.Task{
			ID: taskModel.ID,
			Version: taskModel.Version,
			Title: taskModel.Title,
			Description: taskModel.Description,
			Completed: taskModel.Completed,
			CreatedAt: taskModel.CreatedAt,
			CompletedAt: taskModel.CompletedAt,
			AuthorUserID: taskModel.AuthorUserID,
		}

		return domainTask, nil
	}