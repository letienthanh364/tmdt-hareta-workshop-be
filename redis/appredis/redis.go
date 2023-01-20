package appredis

import (
	"github.com/go-redis/redis/v8"
)

type Redis struct {
	Redis *redis.Client
}

func NewRedis(addr, password string, DB int) *Redis {
	temp := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       DB,
	})
	return &Redis{Redis: temp}
}
