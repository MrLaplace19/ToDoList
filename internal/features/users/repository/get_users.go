package users_repository

import (
	"context"
	"fmt"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
)

func (r *CachedUserRepository) GetUsers(
		ctx context.Context,
		limit *int,
		offset *int,
	) ([]domain.User, error){
		usersDomain, err := r.db.GetUsers(ctx, limit, offset)
		if err != nil {
			return nil, fmt.Errorf("get users from db failed: %w", err)
		}

		return usersDomain, nil
	}