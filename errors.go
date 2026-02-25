package redislock

import "errors"

var (
	ErrLockAlreadyHeld   = errors.New("lock is already held")
	ErrLockNotHeld      = errors.New("lock is not held")
	ErrLockExpired      = errors.New("lock has expired")
	ErrQuorumNotReached = errors.New("failed to reach quorum in RedLock")
	ErrContextCanceled  = errors.New("operation canceled by context")
)
