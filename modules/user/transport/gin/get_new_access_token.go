package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/components/tokenprovider/jwt"
	"demo/modules/user/userbiz"
	"github.com/gin-gonic/gin"
	"net/http"
)

type GetAccessToken struct {
	RefreshToken string `json:"refresh_token"`
}

func GetNewAccessToken(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data GetAccessToken
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		tokenProvider := jwt.NewTokenJWTProvider(appCtx.SecretKey())
		biz := userbiz.NewGetAccessTokenBiz(tokenProvider)
		resp, err := biz.GetNewAccessToken(c.Request.Context(), data.RefreshToken)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, gin.H{
			"access_token": *resp,
		})
	}
}
