package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/user/userbiz"
	"demo/modules/user/usermodel"
	"demo/modules/user/userstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func VerifyEmail(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data usermodel.UserVerify
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := userstorage.NewSqlStore(db)
		biz := userbiz.NewAuthMail(store)
		res, err := biz.AuthenticateEmail(c.Request.Context(), data)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(res))
	}
}
