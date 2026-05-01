package redispool

import (
	"context"
	"fmt"

	"github.com/canfire/goar/config"
	"github.com/redis/go-redis/v9"
)

var stdRedis *redis.Client

func InitRedisWithConfig(cfg *config.RedisConfig) (*redis.Client, error) {
	rds := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	err := rds.Ping(context.Background()).Err()
	if err != nil {
		return nil, fmt.Errorf("ping redis failed: %s", err)
	}
	stdRedis = rds
	return rds, nil
}

func InitRedis(addr, password string, db int) (*redis.Client, error) {
	return InitRedisWithConfig(&config.RedisConfig{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
}

func Redis() *redis.Client {
	if stdRedis == nil {
		panic("redis is nil, please call InitRedis first")
	}
	return stdRedis
}