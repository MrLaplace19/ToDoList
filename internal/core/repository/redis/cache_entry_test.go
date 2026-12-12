package core_redis_repository

import (
	"context"
	"net"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCacheEntryRejectsFillAfterInvalidation(t *testing.T) {
	addr := os.Getenv("REDIS_TEST_ADDR")
	if addr == "" {
		t.Skip("set REDIS_TEST_ADDR to run against Redis")
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, err := NewRedisClient(ctx, Config{Host: host, Port: port, PingTimeOut: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	key := "todoapp:test:" + uuid.NewString()
	defer client.Del(ctx, key)
	_, fillBeforeDelete, err := client.ReadCacheEntry(ctx, key)
	if err != nil || fillBeforeDelete == nil {
		t.Fatalf("reserve empty key: fill available = %t, error = %v", fillBeforeDelete != nil, err)
	}
	if err := client.Del(ctx, key).Err(); err != nil {
		t.Fatal(err)
	}
	_, fillAfterDelete, err := client.ReadCacheEntry(ctx, key)
	if err != nil || fillAfterDelete == nil {
		t.Fatalf("reserve invalidated key: fill available = %t, error = %v", fillAfterDelete != nil, err)
	}
	if err := fillBeforeDelete(ctx, []byte(`{"version":1}`)); err != nil {
		t.Fatal(err)
	}
	if data, _, err := client.ReadCacheEntry(ctx, key); data != nil || err != nil {
		t.Fatalf("invalidated fill was visible: data = %s, error = %v", data, err)
	}
	fresh := `{"version":2}`
	if err := fillAfterDelete(ctx, []byte(fresh)); err != nil {
		t.Fatal(err)
	}
	if data, _, err := client.ReadCacheEntry(ctx, key); string(data) != fresh || err != nil {
		t.Fatalf("read fresh cache entry: data = %s, error = %v", data, err)
	}
}
