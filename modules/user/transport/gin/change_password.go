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

func ChangePassword(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data usermodel.UserChangePassword
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}

		db := appCtx.GetMainDBConnection()
		store := userstorage.NewSQLStore(db)
		biz := userbiz.NewChangePasswordBiz(store)
		user := c.MustGet(common.CurrentUser).(*usermodel.User)

		if err := biz.ChangePassword(c.Request.Context(), user, &data, appCtx.GetRedis()); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
