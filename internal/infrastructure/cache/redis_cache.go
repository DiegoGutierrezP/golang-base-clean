package cache

import (
	"context"
	"crypto/tls"
	"fmt"
	"msa-auth-mfa/internal/config"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisCache(conf *config.Config) *RedisCache {

	addr := fmt.Sprintf("%v:%v", conf.Redis.Host, conf.Redis.Port)

	rdb := redis.NewClient(&redis.Options{
		Addr:      addr,
		Password:  conf.Redis.Password,
		TLSConfig: &tls.Config{},
		DB:        0,
	})

	return &RedisCache{
		client: rdb,
		ctx:    context.Background(),
	}
}

func (r *RedisCache) Set(key string, value string, ttl time.Duration) error {
	return r.client.Set(r.ctx, key, value, ttl).Err() // ttl in seconds
}

func (r *RedisCache) Get(key string) (string, error) {
	return r.client.Get(r.ctx, key).Result()
}

func (r *RedisCache) Delete(key string) error {
	return r.client.Del(r.ctx, key).Err()
}
