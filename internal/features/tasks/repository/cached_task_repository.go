package tasks_repository

import (
	"context"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
	core_logger "github.com/MrLaplace19/ToDoList/internal/core/logger"
)

type CachedTaskRepository struct {
	db    TasksRepository
	cache TaskCache
	log   *core_logger.Logger
}

func NewCachedTaskRepository(
	db TasksRepository,
	cache TaskCache,
	log *core_logger.Logger,
) *CachedTaskRepository {
	return &CachedTaskRepository{
		db:    db,
		cache: cache,
		log:   log,
	}
}

type TasksRepository interface {
	CreateTask(
		ctx context.Context,
		task domain.Task,
	) (domain.Task, error)
	GetTasks(
		ctx context.Context,
		limit *int,
		offset *int,
	) ([]domain.Task, error)
	GetTask(
		ctx context.Context,
		id int,
	) (domain.Task, error)
	DeleteTask(
		ctx context.Context,
		id int,
	) error
	PatchTask(
		ctx context.Context,
		task domain.Task,
		id int,
	) (domain.Task, error)
}

type TaskCache interface {
	GetTask(
		ctx context.Context,
		id int,
	) (domain.Task, bool, func(context.Context, domain.Task) error, error)

	DelTask(
		ctx context.Context,
		id int,
	) error
}
