package redislock

import (
	"context"
	"time"
)

type autoRenewal struct {
	ctx            context.Context
	cancel         context.CancelFunc
	lock           *Lock
	ttl            time.Duration
	interval       time.Duration
	onRenewalFailed func(err error)
}

func newAutoRenewal(ctx context.Context, lock *Lock, ttl time.Duration) *autoRenewal {
	renewalCtx, cancel := context.WithCancel(ctx)
	return &autoRenewal{
		ctx:      renewalCtx,
		cancel:   cancel,
		lock:     lock,
		ttl:      ttl,
		interval: ttl / 3,
	}
}

func (a *autoRenewal) start() {
	go a.run()
}

func (a *autoRenewal) stop() {
	if a.cancel != nil {
		a.cancel()
	}
}

func (a *autoRenewal) run() {
	ticker := time.NewTicker(a.interval)
	defer ticker.Stop()

	for {
		select {
		case <-a.ctx.Done():
			return
		case <-ticker.C:
			err := a.lock.Extend(a.ctx, a.ttl)
			if err != nil {
				if a.onRenewalFailed != nil {
					a.onRenewalFailed(err)
				}
				// Continue trying - don't stop the goroutine on failure
			}
		}
	}
}

func (a *autoRenewal) setOnRenewalFailed(fn func(err error)) {
	a.onRenewalFailed = fn
}
