package redislock

import (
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
