package middleware

import (
	component "demo/components"
	"demo/modules/ip/ipbiz"
	"demo/modules/ip/ipmodel"
	"demo/modules/ip/ipstorage"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/goccy/go-json"
	"time"
)

func IpCaching(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		myredis := appCtx.GetRedis().Redis
		data, err := myredis.Get(c.Request.Context(), "IP:"+ip).Result()

		if err == redis.Nil {
			db := appCtx.GetMainDBConnection()
			store := ipstorage.NewSqlStore(db)
			biz := ipbiz.NewFindBiz(store)
			item, _ := biz.Find(c.Request.Context(), ip)
			if item == nil {
				createBiz := ipbiz.NewCreateBiz(store)
				if err := createBiz.Create(c.Request.Context(), ip); err != nil {
					panic(err)
				}
			}

			item, _ = biz.Find(c.Request.Context(), ip)
			EncodeData, err := json.Marshal(item)
			if err != nil {
				panic(err)
			}
			myredis.SetNX(c.Request.Context(), "IP:"+ip, string(EncodeData), time.Minute*60)
		} else if err != nil {
			panic(err)
		}
		data, err = myredis.Get(c.Request.Context(), "IP:"+ip).Result()

		var DecodeData ipmodel.IP
		if err := json.Unmarshal([]byte(data), &DecodeData); err != nil {
			panic(err)
		}

		c.Set("IP", &DecodeData)
	}
}
