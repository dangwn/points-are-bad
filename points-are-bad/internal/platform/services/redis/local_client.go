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

type LocalRedis struct {
	store   map[string]redisStoreValue
	cleanup bool
}

func NewLocalClient(cleanup ...bool) *LocalRedis {
	if len(cleanup) == 0 {
		cleanup = append(cleanup, false)
	}

	localRedis := &LocalRedis{
		store:   map[string]redisStoreValue{},
		cleanup: cleanup[0],
	}

	if localRedis.cleanup {
		defer func() {
			go func() {
				for {
					currentTime := time.Now()
					for key, value := range localRedis.store {
						if value.exp.Before(currentTime) {
							delete(localRedis.store, key)
						}
					}
					time.Sleep(time.Second)
				}
			}()
		}()
	}

	return localRedis
}

func (r *LocalRedis) Get(key string) (string, error) {
	value, ok := r.store[key]
	if !ok {
		return "", errors.RedisError(fmt.Sprintf("key '%s' not found", key))
	}
	return BytesToString(value.data), nil
}

func (r *LocalRedis) Set(key string, value interface{}, exp time.Duration) error {
	valueBytes := []byte{}
	valueBytes = AppendArg(valueBytes, value)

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
