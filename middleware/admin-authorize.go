package middleware

import (
	"demo/common"
	component "demo/components"
	"demo/modules/user/usermodel"
	"errors"
	"github.com/gin-gonic/gin"
)

func AdminAuthorize(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet(common.CurrentUser).(*usermodel.UserModel)
		if user.Role == "admin" {
			c.Next()
		} else {
			panic(common.ErrNoPermission(errors.New("You dont have permissions")))
		}
	}
}
