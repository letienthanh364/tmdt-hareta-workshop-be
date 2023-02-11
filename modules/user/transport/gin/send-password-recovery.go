package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/user/userbiz"
	"demo/modules/user/userstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

type SendPasswordData struct {
	Username string `json:"username" binding:"required"`
}

func SendPasswordRecoveryLink(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data SendPasswordData
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		mail := appCtx.GetMail()
		store := userstorage.NewSqlStore(db)
		biz := userbiz.NewSendPasswordBiz(store)
		if err := biz.SendRefreshPasswordLink(c.Request.Context(), data.Username, mail); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
