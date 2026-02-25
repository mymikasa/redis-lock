# redis-lock

A production-ready, interface-based distributed lock implementation for Redis using Go.

## Features

- **Single-node locking**: Fast and reliable for simple use cases
- **Redlock algorithm**: High availability with multiple Redis nodes
- **Auto-renewal**: Prevents lock expiration during long-running tasks
- **Retry logic**: Configurable retry for lock acquisition
- **Context support**: Full `context.Context` cancellation support
- **Interface-based design**: Easy to test and extend

## Installation

```bash
go get github.com/mymikasa/redis-lock
```

## Usage

### Single-node lock

```go
import (
	"context"
	"time"
	"github.com/redis/go-redis/v9"
	"github.com/mymikasa/redis-lock"
)

func main() {
	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	lockProvider := redislock.NewRedisLock(client)

	// Acquire lock
	lock, err := lockProvider.Acquire(context.Background(), "my-lock", 10*time.Second)
	if err != nil {
		panic(err)
	}
	defer lock.Release(context.Background())

	// Do work...
}
```

### With auto-renewal

```go
lock, err := lockProvider.Acquire(ctx, "my-lock", 5*time.Second)
if err != nil {
	panic(err)
}
defer lock.StopAutoRenewal()
defer lock.Release(ctx)

// Start auto-renewal
lock.StartAutoRenewal(ctx, 5*time.Second)

// Do long-running work...
```

### Redlock (multi-node)

```go
clients := []*redis.Client{
	redis.NewClient(&redis.Options{Addr: "redis-1:6379"}),
	redis.NewClient(&redis.Options{Addr: "redis-2:6379"}),
	redis.NewClient(&redis.Options{Addr: "redis-3:6379"}),
}
lockProvider := redislock.NewRedLock(clients)

lock, err := lockProvider.Acquire(ctx, "my-lock", 10*time.Second)
if err != nil {
	panic(err)
}
defer lock.Release(ctx)
```

### With retry

```go
opts := redislock.RetryOptions{
	MaxRetries: 5,
	RetryDelay: 100 * time.Millisecond,
}
lock, err := lockProvider.AcquireWithRetry(ctx, "my-lock", 10*time.Second, opts)
if err != nil {
	panic(err)
}
defer lock.Release(ctx)
```

## License

MIT
