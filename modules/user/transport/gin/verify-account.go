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

func VerifyAccount(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		slug := c.Param("slug")
		if slug == "" {
			panic(common.ErrInvalidRequest(errors.New("link does not exist")))
		}
		db := appCtx.GetMainDBConnection()
		store := userstorage.NewSqlStore(db)
		biz := userbiz.NewVerifyAccountBiz(store)
		if err := biz.VerifyAccount(c.Request.Context(), slug); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
