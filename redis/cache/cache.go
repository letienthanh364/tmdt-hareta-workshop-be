package cache

import (
	"context"
	"demo/redis/appredis"
	"github.com/go-redis/cache/v8"
	"sync"
	"time"
)

type Cache struct {
	store *cache.Cache
	sync  *sync.Once
}

func NewCache(r *appredis.Redis) *Cache {
	mycache := cache.New(&cache.Options{
		Redis:        r.Redis,
		LocalCache:   cache.NewTinyLFU(10000, time.Second*1000),
		StatsEnabled: false,
		Marshal:      nil,
		Unmarshal:    nil,
	})
	return &Cache{
		store: mycache,
		sync:  new(sync.Once),
	}
}
func (rd *Cache) Set(ctx context.Context, key string, value interface{}, duration time.Duration) error {
	return rd.store.Set(&cache.Item{
		Ctx:   ctx,
		Key:   key,
		Value: value,
		TTL:   duration,
	})
}
func (rd *Cache) Get(ctx context.Context, key string, value interface{}) error {
	return rd.store.Get(ctx, key, value)
}
func (rd *Cache) Delete(ctx context.Context, key string) error {
	return rd.store.Delete(ctx, key)
}
