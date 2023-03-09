package cartgin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/cart/cartbiz"
	"demo/modules/cart/cartstorage"
	"demo/modules/user/usermodel"
	"github.com/gin-gonic/gin"
	"net/http"
)

func List(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var paging *common.Paging
		if err := c.ShouldBind(&paging); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := cartstorage.NewSqlStore(db)
		biz := cartbiz.NewListBiz(store)

		user := c.MustGet(common.CurrentUser).(*usermodel.UserModel)
		resp, err := biz.List(c.Request.Context(), paging, user.Id)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(resp))
	}
}
