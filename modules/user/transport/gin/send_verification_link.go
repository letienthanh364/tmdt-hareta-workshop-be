package usergin

import (
	"demo/common"
	component "demo/components"
	userbiz "demo/modules/user/biz"
	usermodel "demo/modules/user/model"
	userstorage "demo/modules/user/storage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func SendLink(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data usermodel.UserLink
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		mail := appCtx.GetMail()
		db := appCtx.GetMainDBConnection()
		rdc := appCtx.GetRedis()
		store := userstorage.NewSQLStore(db)
		biz := userbiz.NewSendLinkBiz(store)
		if err := biz.SendLink(c.Request.Context(), data.Email, mail, rdc); err != nil {
			panic(err)
		}

		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
