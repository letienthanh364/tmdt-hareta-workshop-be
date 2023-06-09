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

func Register(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data usermodel.UserCreate
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := userstorage.NewSQLStore(db)
		biz := userbiz.NewUserBiz(store)
		if err := biz.Register(c.Request.Context(), &data); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
