package redislock

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// RedisLock implements single-node Redis locking
type RedisLock struct {
	client *redis.Client
}

// NewRedisLock creates a new RedisLock instance
func NewRedisLock(client *redis.Client) *RedisLock {
	return &RedisLock{client: client}
}

// Acquire attempts to acquire a lock with the given key and TTL
func (r *RedisLock) Acquire(ctx context.Context, key string, ttl time.Duration) (*Lock, error) {
	value := uuid.New().String()

	// Use Lua script for atomic SET if not exists with expiry
	script := `
		if redis.call("exists", KEYS[1]) == 0 then
			redis.call("set", KEYS[1], ARGV[1], "px", ARGV[2])
			return 1
		end
		return 0
	`

	result, err := r.client.Eval(ctx, script, []string{key}, value, int(ttl.Milliseconds())).Int()
	if err != nil {
		return nil, err
	}

	if result == 0 {
		return nil, ErrLockAlreadyHeld
	}

	return &Lock{
		provider: r,
		key:      key,
		value:    value,
	}, nil
}

// AcquireWithRetry attempts to acquire a lock with retry logic
func (r *RedisLock) AcquireWithRetry(ctx context.Context, key string, ttl time.Duration, opts RetryOptions) (*Lock, error) {
	for i := 0; i <= opts.MaxRetries; i++ {
		// Check if context is canceled before attempting to acquire
		if ctx.Err() != nil {
			return nil, ErrContextCanceled
		}

		lock, err := r.Acquire(ctx, key, ttl)
		if err == nil {
			return lock, nil
		}
		// Check for context cancellation errors
		if ctx.Err() != nil {
			return nil, ErrContextCanceled
		}
		if !errors.Is(err, ErrLockAlreadyHeld) {
			return nil, err
		}
		if i < opts.MaxRetries {
			select {
			case <-time.After(opts.RetryDelay):
				continue
			case <-ctx.Done():
				return nil, ErrContextCanceled
			}
		}
	}
	return nil, ErrLockAlreadyHeld
}

// release releases a lock (internal method called by Lock.Release)
func (r *RedisLock) release(ctx context.Context, key string, value string) error {
	// Use Lua script to ensure we only release locks we own
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		end
		return 0
	`

	result, err := r.client.Eval(ctx, script, []string{key}, value).Int()
	if err != nil {
		return err
	}

	if result == 0 {
		return ErrLockNotHeld
	}

	return nil
}

// extend extends the lock TTL (internal method)
func (r *RedisLock) extend(ctx context.Context, key string, value string, ttl time.Duration) error {
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("pexpire", KEYS[1], ARGV[2])
		end
		return 0
	`

	result, err := r.client.Eval(ctx, script, []string{key}, value, int(ttl.Milliseconds())).Int()
	if err != nil {
		return err
	}

	if result == 0 {
		return ErrLockNotHeld
	}

	return nil
}
