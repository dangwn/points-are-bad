package redis

import (
	"fmt"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
)

type redisStoreValue struct {
	data []byte
	exp  time.Time
}

// LocalRedis is an in-memory Redis replacement for local development.
type LocalRedis struct {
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
			for {
				now := time.Now()
				for key, value := range localRedis.store {
					if value.exp.Before(now) {
						delete(localRedis.store, key)
					}
				}
				time.Sleep(time.Second)
			}
		}()
	}

	return localRedis
}

func (r *LocalRedis) Get(key string) (string, error) {
	value, ok := r.store[key]
	if !ok {
		return "", errors.RedisError(fmt.Sprintf("key '%s' not found", key))
	}
	return bytesToString(value.data), nil
}

func (r *LocalRedis) Set(key string, value interface{}, exp time.Duration) error {
	var valueBytes []byte
	valueBytes = appendArg(valueBytes, value)

	r.store[key] = redisStoreValue{
		data: valueBytes,
		exp:  time.Now().Add(exp),
	}
	return nil
}

func (r *LocalRedis) Del(keys ...string) error {
	for _, k := range keys {
		delete(r.store, k)
	}
	return nil
}
