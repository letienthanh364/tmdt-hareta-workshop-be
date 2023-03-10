package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/user/userbiz"
	"demo/modules/user/userstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func GetProfile(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		db := appCtx.GetMainDBConnection()
		store := userstorage.NewSqlStore(db)
		biz := userbiz.NewGetProfileBiz(store)

		user, err := biz.GetProfile(c.Request.Context(), id, appCtx.GetRedis().Redis)

		if err != nil {
			panic(err)
		}

		user.Mask(false)
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(user))
	}
}
