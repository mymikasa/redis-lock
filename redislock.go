package redislock

import (
	"context"
	"time"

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
