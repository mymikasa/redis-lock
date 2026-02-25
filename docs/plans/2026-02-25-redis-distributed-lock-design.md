# Redis Distributed Lock Design

## Overview

A production-ready, interface-based distributed lock implementation for Redis using Go 1.26.0 and go-redis v9. Supports single-node locks and Redlock algorithm for multi-node high availability.

## Architecture

Core is the `LockProvider` interface, with `RedisLock` and `RedLock` implementations. Upper layer calls through interface, abstracting underlying implementation details.

```
┌─────────────────────────────────────────────────────────┐
│                     LockProvider 接口                    │
│  - Acquire(ctx) (*Lock, error)                          │
│  - AcquireWithRetry(ctx, retryOpts) (*Lock, error)      │
│  └─────────────────────────────────────────────────┘   │
                          ↑                                │
         ┌────────────────┼────────────────┐              │
         ↓                ↓                ↓              │
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│   RedisLock     │  │    RedLock      │  │   (预留扩展)     │
│  (单节点)        │  │  (多节点 Redlock)│   │                 │
└─────────────────┘  └─────────────────┘  └─────────────────┘
```

## Components

### LockProvider Interface
```go
type LockProvider interface {
    Acquire(ctx context.Context, key string, ttl time.Duration) (*Lock, error)
    AcquireWithRetry(ctx context.Context, key string, ttl time.Duration, opts RetryOptions) (*Lock, error)
}
```

### Lock Structure
Holds lock ownership and provides operations:
```go
type Lock struct {
    provider LockProvider
    key      string
    value    string // UUID identifier
    renewal  *autoRenewal // Auto-renewal goroutine

    Release(ctx context.Context) error
    Extend(ctx context.Context, ttl time.Duration) error
}
```

### RedisLock Structure
Single-node implementation holding a `redis.Client`:
```go
type RedisLock struct {
    client *redis.Client
}
```

### RedLock Structure
Multi-node implementation holding multiple `RedisLock` instances:
```go
type RedLock struct {
    nodes []*RedisLock
    quorum int // Majority threshold (N/2 + 1)
}
```

### RetryOptions Configuration
```go
type RetryOptions struct {
    MaxRetries  int
    RetryDelay  time.Duration
}
```

### autoRenewal Structure
Background goroutine for periodic lock extension.

## Data Flow

### Acquire Lock Flow
1. User calls `LockProvider.Acquire()`
2. Generate UUID as lock identifier
3. Attempt lock acquisition via Lua script (atomic operation)
4. On success: Return `Lock` instance
5. Optionally: Start auto-renewal goroutine
6. On failure: Return error

### RedLock Multi-Node Acquisition Flow
1. Call `Acquire(key, ttl)`
2. Parallel lock requests to all N nodes
3. Count successful acquisitions S
4. If `S >= quorum` (N/2 + 1): Success, record locked nodes
5. If `S < quorum`: Failure, send release to all locked nodes
6. Return `Lock` or error accordingly

### Auto-Renewal Flow
1. Start auto-renewal goroutine
2. Loop:
   - Sleep(ttl / 3) - renew every 1/3 of TTL
   - Check context cancellation
   - If canceled: exit
   - Send renewal request
   - If renewal fails: log and continue (user decides release)
   - Continue loop

## Error Handling

### Error Types
```go
var (
    ErrLockAlreadyHeld   = errors.New("lock is already held")
    ErrLockNotHeld      = errors.New("lock is not held")
    ErrLockExpired      = errors.New("lock has expired")
    ErrQuorumNotReached = errors.New("failed to reach quorum in RedLock")
    ErrContextCanceled  = errors.New("operation canceled by context")
)
```

### Error Propagation Strategy
- **Redis connection errors**: RedLock tolerates partial failures, requires quorum
- **Context cancellation**: Immediate return with `ErrContextCanceled`, clean up held locks
- **Renewal failures**: Log without immediate release, user decides action
- **Partial node failures**: RedLock tolerates minority failures via quorum mechanism

### Error Recovery
- **Acquisition failure**: RedLock automatically releases locks on all acquired nodes (prevent deadlock)
- **Renewal failure**: Trigger error callback, user decides whether to release
- **Node recovery**: Next lock acquisition uses recovered node automatically

### Context Handling
- All operations support `context.Context` cancellation
- Context cancellation triggers immediate resource cleanup (release lock, stop renewal goroutine)
- Use `defer` for guaranteed resource cleanup

## Testing

### Unit Tests
- **RedisLock**:
  - Basic acquire/release
  - Auto-expiry
  - Concurrent acquisition scenarios
  - Renewal functionality
  - Error scenarios (connection failures, key not found)

- **RedLock**:
  - Basic acquire/release
  - Quorum mechanism validation
  - Node fault tolerance
  - Clock drift simulation
  - Partial failure recovery

- **Lock** structure:
  - Release/Extend methods
  - Auto-renewal start/stop
  - Concurrent safety

### Integration Tests
- Use testcontainers for real Redis instances
- Multi-node RedLock scenarios
- Real concurrent stress testing

### Test Helpers
```go
type mockLockProvider struct { ... }

func waitLockAcquired(t *testing.T, lock *Lock)
func assertLockNotHeld(t *testing.T, provider LockProvider, key string)
```

## Technology Stack
- Language: Go 1.26.0
- Redis Client: go-redis v9
- Lock Identifier: UUID
- Testing: testcontainers for integration tests
