package users_repository

import (
	"context"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
	core_logger "github.com/MrLaplace19/ToDoList/internal/core/logger"
)

type CachedUserRepository struct {
	db        UsersDataBase
	cache     UsersCache
	taskCache TaskCacheInvalidator
	log       *core_logger.Logger
}

type UsersDataBase interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)
	GetUsers(
		ctx context.Context,
		limit *int,
		offset *int,
	) ([]domain.User, error)
	GetUser(
		ctx context.Context,
		userId int,
	) (domain.User, error)
	DeleteUser(
		ctx context.Context,
		userID int,
	) error
	PatchUser(
		ctx context.Context,
		userID int,
		user domain.User,
	) (domain.User, error)
}

type UsersCache interface {
	GetUser(
		ctx context.Context,
		userID int,
	) (domain.User, bool, func(context.Context, domain.User) error, error)

	DeleteUser(
		ctx context.Context,
		id int,
	) error
}

type TaskCacheInvalidator interface {
	DeleteAll(ctx context.Context) error
}

func NewCachedUserRepository(
	db UsersDataBase,
	cache UsersCache,
	taskCache TaskCacheInvalidator,
	log *core_logger.Logger,
) *CachedUserRepository {
	return &CachedUserRepository{
		db:        db,
		cache:     cache,
		taskCache: taskCache,
		log:       log,
	}
}
