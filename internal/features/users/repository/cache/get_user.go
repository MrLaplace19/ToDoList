package users_cache_repository

import (
	"context"
	"fmt"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
	"github.com/MrLaplace19/ToDoList/internal/features/users/repository"
)

func (c *UsersCache) GetUser(
	ctx context.Context,
	id int,
) (domain.User, bool, func(context.Context, domain.User) error, error) {
	data, fill, err := c.redisClient.ReadCacheEntry(ctx, fmt.Sprintf(userKey, id))
	if err != nil {
		return domain.User{}, false, nil, fmt.Errorf("read user from Redis: %w", err)
	}
	if fill != nil {
		return domain.User{}, false, func(ctx context.Context, user domain.User) error {
			data, err := users_repository.ByteFromModel(users_repository.UserModelFromDomain(user))
			if err != nil {
				return err
			}
			return fill(ctx, data)
		}, nil
	}
	if data == nil {
		return domain.User{}, false, nil, nil
	}

	userModel, err := users_repository.ModelFromByte(data...)
	if err != nil {
		return domain.User{}, false, nil, fmt.Errorf("decode user from Redis: %w", err)
	}
	return users_repository.UserDomainFromModel(userModel), true, nil, nil
}
