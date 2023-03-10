package middleware

import (
	"demo/common"
	component "demo/components"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"time"
)

const rateLimit = 40

func RateLimit(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		rdc := appCtx.GetRedis().Redis

		ip := c.ClientIP()
		key := fmt.Sprintf("LIMIT_RATE_IP_%s", ip)
		//rdc.Del(c.Request.Context(), key)
		err := rdc.Watch(c.Request.Context(), func(tx *redis.Tx) error {
			_ = rdc.SetNX(c.Request.Context(), key, 0, time.Minute)
			count, err := rdc.Incr(c.Request.Context(), key).Result()
			if count > rateLimit {
				panic(common.ErrInvalidRequest(errors.New("You have requested so many")))
			}
			if err != nil {
				return err
			}
			return nil
		}, key)
		if err != nil {
			panic(common.ErrInternal(err))
		}
		c.Next()
	}
}
