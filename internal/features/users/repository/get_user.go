package users_repository

import (
	"context"
	"fmt"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
	core_logger "github.com/MrLaplace19/ToDoList/internal/core/logger"
	"go.uber.org/zap"
)

func (c *CachedUserRepository) GetUser(
	ctx context.Context,
	userId int,
) (domain.User, error) {
	log := core_logger.FromContextOr(ctx, c.log)
	userDomainFromCache, found, fill, err := c.cache.GetUser(ctx, userId)

	if err != nil {
		log.Warn(
			"failed to read user from cache, falling back to PostgreSQL",
			zap.Int("user_id", userId),
			zap.Error(err),
		)
	} else if found {
		return userDomainFromCache, nil
	}

	userDomainFromDB, err := c.db.GetUser(ctx, userId)
	if err != nil {
		return domain.User{}, fmt.Errorf("failed to get user from db: %w", err)
	}

	if fill != nil {
		if err := fill(ctx, userDomainFromDB); err != nil {
			log.Warn(
				"failed to populate user cache",
				zap.Int("user_id", userId),
				zap.Error(err),
			)
		}
	}

	return userDomainFromDB, nil
}

func (c *CachedUserRepository) GetUserForPatch(ctx context.Context, userID int) (domain.User, error) {
	return c.db.GetUser(ctx, userID)
}
