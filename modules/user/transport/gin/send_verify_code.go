package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/user/userbiz"
	"demo/modules/user/userstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func SendVerifyCode(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data struct {
			Email string `json:"email"`
		}
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := userstorage.NewSqlStore(db)
		biz := userbiz.NewSendCodeBiz(store)
		if err := biz.SendVerifyCode(c.Request.Context(), data.Email); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
