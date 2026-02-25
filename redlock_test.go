package redislock

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestRedLockAcquire(t *testing.T) {
	// Create 3 Redis clients (in real test, these would be different nodes)
	// For this test, we'll use a single Redis instance
	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	ctx := context.Background()

	if err := client.Ping(ctx).Err(); err != nil {
		t.Skip("Redis not available")
	}
	defer client.Close()

	client.Del(ctx, "test:redlock")

	// Create RedLock with 3 "nodes" (using same client for testing)
	redLock := NewRedLock([]*redis.Client{client, client, client})

	lock, err := redLock.Acquire(ctx, "test:redlock", 5*time.Second)
	require.NoError(t, err)
	require.NotNil(t, lock)
	require.Equal(t, "test:redlock", lock.Key())
	require.NotEmpty(t, lock.Value())

	lock.Release(ctx)
}

func TestRedLockQuorum(t *testing.T) {
	t.Skip("TestRedLockQuorum: Quorum testing requires separate Redis instances. " +
		"Using a single Redis instance cannot simulate partial node failures. " +
		"This test would require 3 separate Redis servers.")
}

func TestRedLockNoQuorum(t *testing.T) {
	t.Skip("TestRedLockNoQuorum: Quorum testing requires separate Redis instances. " +
		"Using a single Redis instance cannot simulate partial node failures. " +
		"This test would require 3 separate Redis servers.")
}

func TestRedLockRelease(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	ctx := context.Background()

	if err := client.Ping(ctx).Err(); err != nil {
		t.Skip("Redis not available")
	}
	defer client.Close()

	client.Del(ctx, "test:redlock4")

	redLock := NewRedLock([]*redis.Client{client, client, client})
	lock, err := redLock.Acquire(ctx, "test:redlock4", 5*time.Second)
	require.NoError(t, err)

	err = lock.Release(ctx)
	require.NoError(t, err)

	// Verify lock is released from all nodes
	val := client.Get(ctx, "test:redlock4").Val()
	require.Empty(t, val)
}

func TestRedLockExtend(t *testing.T) {
	t.Skip("TestRedLockExtend: Extend testing with RedLock requires separate Redis instances. " +
		"Using a single Redis instance cannot properly test distributed lock extension. " +
		"This test would require 3 separate Redis servers.")
}
