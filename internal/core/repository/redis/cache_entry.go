package core_redis_repository

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	fillMarkerPrefix = "fill:"
	fillMarkerTTL    = 10 * time.Second
	cacheEntryTTL    = 60 * time.Second
)

var readOrReserve = redis.NewScript(`
local value = redis.call('GET', KEYS[1])
if value then
    return value
end
if tonumber(ARGV[2]) > 0 then
    redis.call('SET', KEYS[1], ARGV[1], 'PX', ARGV[2])
else
    redis.call('SET', KEYS[1], ARGV[1])
end
return ARGV[1]
`)

var fillIfReserved = redis.NewScript(`
if redis.call('GET', KEYS[1]) == ARGV[1] then
    redis.call('SET', KEYS[1], ARGV[2], 'PX', ARGV[3])
end
return 1
`)

// ReadCacheEntry returns cached JSON or, when this request reserved the key, a
// function that fills it. Deleting the key also cancels any in-flight fill.
func (r *RedisClient) ReadCacheEntry(ctx context.Context, key string) ([]byte, func(context.Context, []byte) error, error) {
	ctx, cancel := context.WithTimeout(ctx, r.OptionalTimeOut())
	defer cancel()

	marker := fillMarkerPrefix + uuid.NewString()
	value, err := readOrReserve.Run(ctx, r, []string{key}, marker, fillMarkerTTL.Milliseconds()).Text()
	if err != nil {
		return nil, nil, err
	}
	if value == marker {
		return nil, func(ctx context.Context, data []byte) error {
			ctx, cancel := context.WithTimeout(ctx, r.OptionalTimeOut())
			defer cancel()
			return fillIfReserved.Run(ctx, r, []string{key}, marker, data, cacheEntryTTL.Milliseconds()).Err()
		}, nil
	}
	if strings.HasPrefix(value, fillMarkerPrefix) {
		return nil, nil, nil
	}
	return []byte(value), nil, nil
}

// CacheGeneration returns the namespace for a group of cache keys. Deleting
// the generation key invalidates the group. Old entries expire on their own.
func (r *RedisClient) CacheGeneration(ctx context.Context, key string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, r.OptionalTimeOut())
	defer cancel()

	return readOrReserve.Run(ctx, r, []string{key}, uuid.NewString(), 0).Text()
}
