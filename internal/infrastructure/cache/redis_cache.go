package cache

import (
	"context"
	"fmt"
	"msa-auth-mfa/internal/config"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisCache(conf config.Config) *RedisCache {

	addr := fmt.Sprintf("%v:%v", conf.Redis.Host, conf.Redis.Port)

	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: conf.Redis.Password, // si no hay password, dejar vacío
		DB:       0,
	})

	return &RedisCache{
		client: rdb,
		ctx:    context.Background(),
	}
}

func (r *RedisCache) Set(key string, value string, ttlSeconds int) error {
	return r.client.Set(r.ctx, key, value, time.Duration(ttlSeconds)*time.Second).Err()
}

func (r *RedisCache) Get(key string) (string, error) {
	return r.client.Get(r.ctx, key).Result()
}

func (r *RedisCache) Delete(key string) error {
	return r.client.Del(r.ctx, key).Err()
}
