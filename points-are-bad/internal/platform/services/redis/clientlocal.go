package redis

import (
	"fmt"
	"sync"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
)

type redisStoreValue struct {
	data []byte
	exp  time.Time
}

// LocalRedis is an in-memory Redis replacement for local development.
type LocalRedis struct {
	mu      sync.RWMutex
	store   map[string]redisStoreValue
	cleanup bool
}

// NewLocalClient creates a LocalRedis, optionally with background expiry cleanup.
func NewLocalClient(cleanup ...bool) *LocalRedis {
	doCleanup := len(cleanup) > 0 && cleanup[0]

	localRedis := &LocalRedis{
		store:   map[string]redisStoreValue{},
		cleanup: doCleanup,
	}

	if localRedis.cleanup {
		go func() {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()

			for {
				<-ticker.C
				now := time.Now()

				localRedis.mu.Lock()
				for key, value := range localRedis.store {
					if value.exp.Before(now) {
						delete(localRedis.store, key)
					}
				}
				localRedis.mu.Unlock()
			}
		}()
	}

	return localRedis
}

// Get returns the string value stored for key.
func (r *LocalRedis) Get(key string) (string, error) {
	r.mu.RLock()
	value, ok := r.store[key]
	r.mu.RUnlock()
	if !ok {
		return "", errors.RedisError(fmt.Sprintf("key '%s' not found", key))
	}

	if value.exp.Before(time.Now()) {
		r.mu.Lock()
		delete(r.store, key)
		r.mu.Unlock()
		return "", errors.RedisError(fmt.Sprintf("key '%s' not found", key))
	}

	return bytesToString(value.data), nil
}

// Set stores key with a value and expiration.
func (r *LocalRedis) Set(key string, value interface{}, exp time.Duration) error {
	var valueBytes []byte
	valueBytes = appendArg(valueBytes, value)

	r.mu.Lock()
	r.store[key] = redisStoreValue{
		data: valueBytes,
		exp:  time.Now().Add(exp),
	}
	r.mu.Unlock()
	return nil
}

// Del removes all provided keys.
func (r *LocalRedis) Del(keys ...string) error {
	r.mu.Lock()
	for _, k := range keys {
		delete(r.store, k)
	}
	r.mu.Unlock()
	return nil
}

// FlushAll removes all keys from the local store.
func (r *LocalRedis) FlushAll() error {
	r.mu.Lock()
	r.store = map[string]redisStoreValue{}
	r.mu.Unlock()
	return nil
}
