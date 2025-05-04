package service

import (
	"context"
	"github.com/go-redis/redis/v8"
	"leaderboardcenter/internal/conf"
	"log"
)

type RedisService struct {
	client *redis.Client
}

func NewRedisService() *RedisService {
	cfg := conf.RC().RedisCfg
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Address,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		log.Fatalf("redis center init fail, err:%s", err.Error())
	}
	log.Println("redis center init success")
	return &RedisService{
		client: rdb,
	}
}

func (r *RedisService) GetClient() *redis.Client {
	return r.client
}
