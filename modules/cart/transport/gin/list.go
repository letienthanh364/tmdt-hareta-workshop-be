package cartgin

import (
	"demo/common"
	component "demo/components"
	cartbiz "demo/modules/cart/biz"
	cartstorage "demo/modules/cart/storage"
	usermodel "demo/modules/user/model"
	"github.com/gin-gonic/gin"
	"net/http"
)

func List(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var paging common.Paging
		if err := c.ShouldBind(&paging); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := cartstorage.NewSQLStore(db)
		biz := cartbiz.NewListBiz(store)
		user := c.MustGet(common.CurrentUser).(*usermodel.User)
		res, err := biz.List(c.Request.Context(), user, &paging)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.NewSuccessResponse(res, paging, nil))
	}
}
