package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/user/userbiz"
	"demo/modules/user/userstorage"
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
)

func VerifyForgotPasswordSlug(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		data := c.Param("slug")
		if data == "" {
			panic(common.ErrInvalidRequest(errors.New("slug cannot be empty")))
		}
		db := appCtx.GetMainDBConnection()
		store := userstorage.NewSqlStore(db)
		biz := userbiz.NewVerifyForgotPasswordSlugBiz(store)
		if err := biz.VerifyForgotPasswordSlug(c.Request.Context(), data); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
