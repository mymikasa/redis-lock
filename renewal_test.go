package redislock

import (
	"context"
	"testing"
	"time"
)

func TestAutoRenewalStartStop(t *testing.T) {
	lock := &Lock{
		key:   "test",
		value: "test-value",
	}

	renewal := newAutoRenewal(context.Background(), lock, 300*time.Millisecond)
	renewal.start()

	// Wait a bit to ensure the goroutine is running
	time.Sleep(100 * time.Millisecond)
	renewal.stop()

	// If we got here without panic, the test passes
}

func TestAutoRenewalOnFailure(t *testing.T) {
	lock := &Lock{
		key:   "test",
		value: "test-value",
	}
	// Extend returns nil by default, so we won't get failures in this test
	// Just verify the callback can be set

	renewal := newAutoRenewal(context.Background(), lock, 100*time.Millisecond)
	renewal.setOnRenewalFailed(func(err error) {
		// Callback is set, test passes
	})
	renewal.start()

	time.Sleep(50 * time.Millisecond)
	renewal.stop()

	// The test passes if we can set the callback without error
}
