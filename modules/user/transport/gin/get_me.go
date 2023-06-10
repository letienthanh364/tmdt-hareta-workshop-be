package usergin

import (
	"demo/common"
	component "demo/components"
	usermodel "demo/modules/user/model"
	"github.com/gin-gonic/gin"
	"net/http"
)

func GetMe(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet(common.CurrentUser).(*usermodel.User)
		user.Mask(false)
		if user.Avatar != nil {
			user.Avatar.Mask(false)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(user))
	}
}
