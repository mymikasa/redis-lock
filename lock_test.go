package redislock

import (
	"context"
	"testing"
)

func TestLockValueAndKey(t *testing.T) {
	lock := &Lock{
		key:   "test-key",
		value: "test-value",
	}

	if lock.Key() != "test-key" {
		t.Errorf("expected key 'test-key', got '%s'", lock.Key())
	}

	if lock.Value() != "test-value" {
		t.Errorf("expected value 'test-value', got '%s'", lock.Value())
	}
}

func TestLockReleaseWithoutProvider(t *testing.T) {
	lock := &Lock{}
	err := lock.Release(context.Background())
	if err != ErrLockNotHeld {
		t.Errorf("expected ErrLockNotHeld, got %v", err)
	}
}

func TestLockExtendWithoutProvider(t *testing.T) {
	lock := &Lock{}
	err := lock.Extend(context.Background(), 10000)
	if err != ErrLockNotHeld {
		t.Errorf("expected ErrLockNotHeld, got %v", err)
	}
}
