package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/components/hasher"
	"demo/modules/user/userbiz"
	"demo/modules/user/usermodel"
	"demo/modules/user/userstorage"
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
		store := userstorage.NewSqlStore(db)
		md5 := hasher.NewMd5Hash()
		biz := userbiz.NewChangePasswordBiz(store, md5)
		redis := appCtx.GetRedis()

		user := c.MustGet(common.CurrentUser).(*usermodel.UserModel)
		if err := biz.ChangePassword(c.Request.Context(), user, &data, redis); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("password changed"))
	}
}
