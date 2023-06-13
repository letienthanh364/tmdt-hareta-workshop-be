package cartgin

import (
	"demo/common"
	component "demo/components"
	cartbiz "demo/modules/cart/biz"
	cartmodel "demo/modules/cart/model"
	cartstorage "demo/modules/cart/storage"
	itemstorage "demo/modules/item/storage"
	usermodel "demo/modules/user/model"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Update(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data cartmodel.CartUpdate
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := cartstorage.NewSQLStore(db)
		itemStore := itemstorage.NewSQLStore(db)
		biz := cartbiz.NewUpdateBiz(store, itemStore)
		user := c.MustGet(common.CurrentUser).(*usermodel.User)
		err := biz.Update(c.Request.Context(), user, &data)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
