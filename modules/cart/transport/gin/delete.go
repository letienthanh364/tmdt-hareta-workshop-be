package cartgin

import (
	"demo/common"
	component "demo/components"
	cartbiz "demo/modules/cart/biz"
	cartmodel "demo/modules/cart/model"
	cartstorage "demo/modules/cart/storage"
	usermodel "demo/modules/user/model"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Delete(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data cartmodel.CartDelete
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := cartstorage.NewSQLStore(db)
		biz := cartbiz.NewDeleteBiz(store)
		user := c.MustGet(common.CurrentUser).(*usermodel.User)
		err := biz.Delete(c.Request.Context(), user, &data)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
