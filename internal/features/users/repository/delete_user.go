package users_repository

import (
	"context"
	"fmt"

	core_logger "github.com/MrLaplace19/ToDoList/internal/core/logger"
	"go.uber.org/zap"
)

func (r *CachedUserRepository) DeleteUser(
	ctx context.Context,
	userID int,
) error {

	log := core_logger.FromContextOr(ctx, r.log)

	err := r.db.DeleteUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to delete user from db: %w", err)
	}

	// The database change has committed even if the request was canceled.
	ctx = context.WithoutCancel(ctx)
	if err := r.cache.DeleteUser(ctx, userID); err != nil {
		log.Warn(
			"failed to invalidate user cache after deletion",
			zap.Int("user_id", userID),
			zap.Error(err),
		)
	}

	if err := r.taskCache.DeleteAll(ctx); err != nil {
		log.Warn(
			"failed to invalidate task cache after deleting user",
			zap.Int("user_id", userID),
			zap.Error(err),
		)
	}

	return nil
}
