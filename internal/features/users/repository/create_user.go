package users_repository

import (
	"context"
	"fmt"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
)

func (c *CachedUserRepository) CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error){
		userDomain, err := c.db.CreateUser(ctx, user)
		if err !=nil{
			return domain.User{}, fmt.Errorf("create user on data base: %w", err)
		}

		return userDomain, nil
}