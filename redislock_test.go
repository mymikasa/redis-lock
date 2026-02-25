package redislock

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestRedisLockAcquire(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	ctx := context.Background()

	// Skip test if Redis is not available
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skip("Redis not available")
	}
	defer client.Close()

	// Clear the test key
	client.Del(ctx, "test:lock")

	lockProvider := NewRedisLock(client)
	lock, err := lockProvider.Acquire(ctx, "test:lock", 5*time.Second)

	require.NoError(t, err)
	require.NotNil(t, lock)
	require.Equal(t, "test:lock", lock.Key())
	require.NotEmpty(t, lock.Value())

	// Clean up
	lock.Release(ctx)
}

func TestRedisLockAcquireAlreadyHeld(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	ctx := context.Background()

	if err := client.Ping(ctx).Err(); err != nil {
		t.Skip("Redis not available")
	}
	defer client.Close()

	client.Del(ctx, "test:lock2")

	lockProvider := NewRedisLock(client)
	lock1, err := lockProvider.Acquire(ctx, "test:lock2", 5*time.Second)
	require.NoError(t, err)

	// Try to acquire the same lock again
	_, err = lockProvider.Acquire(ctx, "test:lock2", 5*time.Second)
	require.ErrorIs(t, err, ErrLockAlreadyHeld)

	lock1.Release(ctx)
}
