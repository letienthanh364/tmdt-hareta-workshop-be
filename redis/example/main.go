package main

import (
	"context"
	"demo/common"
	"demo/redis/appredis"
	"fmt"
	"time"
)

func main() {
	rd := appredis.NewRedis(common.RedisPort, "", 0)
	rd.Redis.Set(context.Background(), "user:2:123312", 1, time.Minute)

	fmt.Println(fmt.Sprintf("%s:%d:%s", "ahihi", 1, "ahihi"))
	keys, _ := rd.Redis.Keys(context.Background(), "user:*").Result()
	for _, key := range keys {
		fmt.Println(key)
	}
}
