package middleware

import (
	component "demo/components"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

func IpIdentify(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		myredis := appCtx.GetRedis().Redis
		_ = myredis.SetNX(c.Request.Context(), "IP:"+ip, 1, 10000)
		_, err := myredis.Get(c.Request.Context(), "IP:"+ip).Result()

		if err == redis.Nil {

		} else if err != nil {
			panic(err)
		}
	}
}
