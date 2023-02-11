package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/user/userbiz"
	"demo/modules/user/userstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

type SendLinkVerifyData struct {
	Username string `json:"username" binding:"required"`
}

func SendLinkVerifyAccount(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data SendLinkVerifyData
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		mail := appCtx.GetMail()
		store := userstorage.NewSqlStore(db)
		biz := userbiz.NewSendLinkVerifyBiz(store)
		if err := biz.SendLinkVerify(c.Request.Context(), data.Username, mail); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
