package users_repository

import (
	"context"
	"fmt"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
	core_logger "github.com/MrLaplace19/ToDoList/internal/core/logger"
	"go.uber.org/zap"
)

func (r *CachedUserRepository) PatchUser(
	ctx context.Context,
	userID int,
	userDomain domain.User,
) (domain.User, error) {

	log := core_logger.FromContextOr(ctx, r.log)

	userPatchDomain, err := r.db.PatchUser(ctx, userID, userDomain)
	if err != nil {
		return domain.User{}, fmt.Errorf("failed to patch user: %w", err)
	}

	if err := r.cache.DeleteUser(context.WithoutCancel(ctx), userID); err != nil {
		log.Warn(
			"failed to invalidate user cache after update",
			zap.Int("user_id", userID),
			zap.Error(err),
		)
	}

	return userPatchDomain, nil
}
