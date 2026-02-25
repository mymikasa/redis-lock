package redislock

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// RedLock implements distributed locking using the Redlock algorithm
type RedLock struct {
	nodes  []*RedisLock
	quorum int
}

// NewRedLock creates a new RedLock instance from multiple Redis clients
func NewRedLock(clients []*redis.Client) *RedLock {
	nodes := make([]*RedisLock, len(clients))
	for i, client := range clients {
		nodes[i] = NewRedisLock(client)
	}
	quorum := len(nodes)/2 + 1
	return &RedLock{
		nodes:  nodes,
		quorum: quorum,
	}
}

// Acquire attempts to acquire a lock using the Redlock algorithm
func (r *RedLock) Acquire(ctx context.Context, key string, ttl time.Duration) (*Lock, error) {
	value := uuid.New().String()
	lockedNodes := make([]int, 0, len(r.nodes))

	// Try to acquire lock on all nodes in parallel
	type result struct {
		index int
		err   error
	}
	resultChan := make(chan result, len(r.nodes))

	for i := range r.nodes {
		go func(idx int) {
			lock, err := r.nodes[idx].Acquire(ctx, key, ttl)
			if err == nil {
				// Verify we got the right value
				if lock.value == value {
					resultChan <- result{index: idx, err: nil}
					return
				}
				// Someone else beat us to it, release our lock
				r.nodes[idx].release(ctx, key, lock.value)
			}
			resultChan <- result{index: idx, err: err}
		}(i)
	}

	// Collect results
	for range r.nodes {
		res := <-resultChan
		if res.err == nil {
			lockedNodes = append(lockedNodes, res.index)
		}
	}

	// Check if we reached quorum
	if len(lockedNodes) < r.quorum {
		// Release all acquired locks
		for _, idx := range lockedNodes {
			r.nodes[idx].release(ctx, key, value)
		}
		return nil, ErrQuorumNotReached
	}

	return &Lock{
		provider: r,
		key:      key,
		value:    value,
		renewal:  nil,
	}, nil
}

// AcquireWithRetry attempts to acquire a lock with retry logic
func (r *RedLock) AcquireWithRetry(ctx context.Context, key string, ttl time.Duration, opts RetryOptions) (*Lock, error) {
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
		if !errors.Is(err, ErrQuorumNotReached) {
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
	return nil, ErrQuorumNotReached
}

// release releases the lock from all nodes
func (r *RedLock) release(ctx context.Context, key string, value string) error {
	for _, node := range r.nodes {
		node.release(ctx, key, value)
	}
	return nil
}

// extend extends the lock TTL on all nodes
func (r *RedLock) extend(ctx context.Context, key string, value string, ttl time.Duration) error {
	for _, node := range r.nodes {
		node.extend(ctx, key, value, ttl)
	}
	return nil
}
