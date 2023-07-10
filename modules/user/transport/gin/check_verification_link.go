package usergin

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"hareta/common"
	userbiz "hareta/modules/user/biz"
	userstorage "hareta/modules/user/storage"
	"net/http"
)

func CheckLink(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		link := c.Param("id")
		db := sc.MustGet(common.PluginGorm).(*gorm.DB)

		rdc := sc.MustGet(common.PluginRedis).(*redis.Client)
		store := userstorage.NewSQLStore(db)
		biz := userbiz.NewCheckLinkBiz(store)
		if err := biz.CheckLink(c.Request.Context(), rdc, link); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
