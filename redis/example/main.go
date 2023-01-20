package main

import (
	"context"
	"demo/common"
	"demo/redis/appredis"
	"demo/redis/cache"
	"fmt"
	"time"
)

func main() {
	rd := appredis.NewRedis(common.RedisPort, "", 0)
	caching := cache.NewCache(rd)
	if err := caching.Set(context.Background(), "ahihi", 123, time.Hour); err != nil {
		fmt.Println(err)
		fmt.Println("hello")
		return
	}
	var result int
	if err := caching.Get(context.Background(), "ahihi", &result); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result)
}
