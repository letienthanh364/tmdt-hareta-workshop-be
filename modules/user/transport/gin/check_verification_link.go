package usergin

import (
	"demo/common"
	component "demo/components"
	userbiz "demo/modules/user/biz"
	userstorage "demo/modules/user/storage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func CheckLink(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		link := c.Param("id")
		db := appCtx.GetMainDBConnection()
		rdc := appCtx.GetRedis()
		store := userstorage.NewSQLStore(db)
		biz := userbiz.NewCheckLinkBiz(store)
		if err := biz.CheckLink(c.Request.Context(), rdc, link); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
