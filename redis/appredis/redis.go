package appredis

import (
	"context"
	"demo/components/asyncjob"
	"github.com/go-redis/redis/v8"
	"sync"
	"time"
)

type Redis struct {
	Redis *redis.Client
	mu    *sync.RWMutex
}

func NewRedis(addr, password string, DB int) *Redis {
	temp := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       DB,
	})
	return &Redis{Redis: temp, mu: new(sync.RWMutex)}
}

func (s *Redis) Set(ctx context.Context, key string, value interface{}, TTL time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	job := asyncjob.NewJob(func(ctx context.Context) error {
		if err := s.Redis.Set(ctx, key, value, TTL).Err(); err != nil {
			return err
		}
		return nil
	})
	job.SetRetryDurations(time.Millisecond*200, time.Millisecond*300, time.Millisecond*400)
	if err := job.ExecuteWithRetry(ctx); err != nil {
		return err
	}
	return nil
}

func (s *Redis) Get(ctx context.Context, key string) (interface{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, err := s.Redis.Get(ctx, key).Result()
	return value, err
}

func (s *Redis) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Redis.Del(ctx, key).Err()
}

func (s *Redis) DeleteAllSessionID(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	job := asyncjob.NewJob(func(ctx context.Context) error {
		keys, _ := s.Redis.Keys(ctx, key).Result()
		for _, value := range keys {
			if err := s.Redis.Del(ctx, value).Err(); err != nil {
				return err
			}
		}
		return nil
	})
	job.SetRetryDurations(time.Millisecond*200, time.Millisecond*300, time.Millisecond*400)
	if err := job.ExecuteWithRetry(ctx); err != nil {
		return err
	}
	return nil
}
