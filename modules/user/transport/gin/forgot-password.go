package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/components/hasher"
	"demo/modules/user/userbiz"
	"demo/modules/user/userstorage"
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
)

type ForgotPasswordData struct {
	Password string `json:"password"`
}

func ForgotPassword(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		slug := c.Param("slug")

		var data ForgotPasswordData

		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		if slug == "" {
			panic(common.ErrInvalidRequest(errors.New("slug can not be empty")))
		}
		db := appCtx.GetMainDBConnection()
		store := userstorage.NewSqlStore(db)
		hash := hasher.NewMd5Hash()
		biz := userbiz.NewForgotPasswordBiz(store, hash)
		if err := biz.ChangePassword(c.Request.Context(), slug, data.Password); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
