package usergin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/user/userbiz"
	"demo/modules/user/userstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func ListUsers(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var paging common.Paging
		if err := c.ShouldBind(&paging); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := userstorage.NewSqlStore(db)
		biz := userbiz.NewLIstBiz(store)
		users, err := biz.ListUser(c.Request.Context(), &paging)

		if err != nil {
			panic(err)
		}

		c.JSON(http.StatusOK, common.SimpleSuccessResponse(users))
	}
}
