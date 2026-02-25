package redislock

import (
	"context"
	"time"
)

// LockProvider defines the interface for lock acquisition
type LockProvider interface {
	Acquire(ctx context.Context, key string, ttl time.Duration) (*Lock, error)
	AcquireWithRetry(ctx context.Context, key string, ttl time.Duration, opts RetryOptions) (*Lock, error)
}

// RetryOptions configures retry behavior for lock acquisition
type RetryOptions struct {
	MaxRetries  int           // Maximum number of retry attempts
	RetryDelay  time.Duration // Delay between retry attempts
}

// autoRenewal handles automatic lock renewal (stub - implemented in Task 6)
type autoRenewal struct{}

// Lock represents an acquired lock
type Lock struct {
	provider LockProvider
	key      string
	value    string
	renewal  *autoRenewal
}

// Release releases the lock
func (l *Lock) Release(ctx context.Context) error {
	return nil
}

// Extend extends the lock TTL
func (l *Lock) Extend(ctx context.Context, ttl time.Duration) error {
	return nil
}

// Value returns the lock identifier
func (l *Lock) Value() string {
	return l.value
}

// Key returns the lock key
func (l *Lock) Key() string {
	return l.key
}
