package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/user/userbiz"
	"demo/modules/user/userstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

type Data struct {
	Email string `json:"email"`
}

func SendRefreshPassCode(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data Data
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := userstorage.NewSqlStore(db)
		biz := userbiz.NewSendPasswordCode(store)
		if err := biz.SendPasswordCode(c.Request.Context(), data.Email); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
