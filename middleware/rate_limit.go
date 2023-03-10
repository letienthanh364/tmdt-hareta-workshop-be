package middleware

import (
	"demo/common"
	component "demo/components"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"time"
)

func RateLimit(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		redis := appCtx.GetRedis()
		ip := c.ClientIP()

		key := fmt.Sprintf("ip:%s", ip)
		data, err := redis.Get(c.Request.Context(), key)
		if err != nil {
			panic(common.ErrInternal(err))
		}

		value := data.(int)
		if data == nil {
			if err := redis.Set(c.Request.Context(), key, int(1), time.Minute); err != nil {
				panic(common.ErrInternal(err))
			}
		} else {
			if value == 50 {
				panic(common.ErrInvalidRequest(errors.New("You have reach the limit of number requests")))
			}
			if err := redis.Set(c.Request.Context(), key, value+1, 0); err != nil {
				panic(common.ErrInternal(err))
			}
		}
		c.Next()
	}
}
