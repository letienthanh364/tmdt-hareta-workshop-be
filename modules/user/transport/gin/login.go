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

func Login(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data usermodel.UserLogin
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		secretKey := appCtx.SecretKey()
		store := userstorage.NewSQLStore(db)
		biz := userbiz.NewLoginBiz(store)
		token, err := biz.Login(c.Request.Context(), &data, secretKey, appCtx.GetRedis())
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(token))
	}
}
