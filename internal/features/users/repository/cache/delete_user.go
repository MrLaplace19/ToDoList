package users_cache_repository

import (
	"context"
	"fmt"
)

func (c *UsersCache) DeleteUser(
	ctx context.Context,
	id int,
) error {
	ctx, cancel := context.WithTimeout(ctx, c.redisClient.OptionalTimeOut())
	defer cancel()

	return c.redisClient.Del(ctx, fmt.Sprintf(userKey, id)).Err()
}
