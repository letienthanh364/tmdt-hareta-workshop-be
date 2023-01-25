package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/user/userbiz"
	"demo/modules/user/userstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

type VerifyData struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

func VerifyRefreshPasscode(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data VerifyData
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := userstorage.NewSqlStore(db)
		biz := userbiz.NewVerifyRequestPasscodeBiz(store)
		value, err := biz.VerifyRequestPasscode(c.Request.Context(), data.Email, data.Code)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(value))
	}
}
