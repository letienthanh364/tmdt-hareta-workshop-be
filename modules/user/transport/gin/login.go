package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/components/hasher"
	"demo/components/tokenprovider/jwt"
	"demo/modules/user/userbiz"
	"demo/modules/user/usermodel"
	"demo/modules/user/userstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Login(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var user usermodel.UserLogin
		if err := c.ShouldBind(&user); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		tokenProvider := jwt.NewTokenJWTProvider(appCtx.SecretKey())
		store := userstorage.NewSqlStore(db)
		md5 := hasher.NewMd5Hash()
		redis := appCtx.GetRedis()
		biz := userbiz.NewLoginBusiness(store, tokenProvider, md5, 60*60*24*30)
		account, err := biz.Login(c.Request.Context(), &user, redis)

		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, gin.H{
			"access_token":  account.AccessToken,
			"refresh_token": account.RefreshToken,
		})
	}
}
