package middleware

import (
	"demo/common"
	component "demo/components"
	usermodel "demo/modules/user/model"
	"errors"
	"github.com/gin-gonic/gin"
)

func RequiredAdminAuth(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet(common.CurrentUser).(*usermodel.User)
		if user.Role == "admin" {
			c.Next()
			return
		}
		panic(common.ErrNoPermission(errors.New("you dont have permission")))
	}
}
