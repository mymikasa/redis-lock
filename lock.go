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

// Lock represents an acquired lock
type Lock struct {
	provider LockProvider
	key      string
	value    string
	renewal  *autoRenewal
}

// Release releases the lock
func (l *Lock) Release(ctx context.Context) error {
	switch p := l.provider.(type) {
	case *RedisLock:
		return p.release(ctx, l.key, l.value)
	case *RedLock:
		return p.release(ctx, l.key, l.value)
	default:
		return ErrLockNotHeld
	}
}

// Extend extends the lock TTL
func (l *Lock) Extend(ctx context.Context, ttl time.Duration) error {
	switch p := l.provider.(type) {
	case *RedisLock:
		return p.extend(ctx, l.key, l.value, ttl)
	case *RedLock:
		return p.extend(ctx, l.key, l.value, ttl)
	default:
		return ErrLockNotHeld
	}
}

// Value returns the lock identifier
func (l *Lock) Value() string {
	return l.value
}

// Key returns the lock key
func (l *Lock) Key() string {
	return l.key
}

// StartAutoRenewal starts a background goroutine to auto-renew the lock
func (l *Lock) StartAutoRenewal(ctx context.Context, ttl time.Duration) {
	l.renewal = newAutoRenewal(ctx, l, ttl)
	l.renewal.start()
}

// StopAutoRenewal stops the auto-renewal goroutine
func (l *Lock) StopAutoRenewal() {
	if l.renewal != nil {
		l.renewal.stop()
		l.renewal = nil
	}
}
