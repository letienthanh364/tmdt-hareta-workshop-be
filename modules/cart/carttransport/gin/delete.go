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

type DataDelete struct {
	ItemID int `json:"item_id"`
}

func Delete(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data DataDelete
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := cartstorage.NewSqlStore(db)
		biz := cartbiz.NewDeleteBiz(store)
		user := c.MustGet(common.CurrentUser).(*usermodel.UserModel)
		if err := biz.Delete(c.Request.Context(), user.Id, data.ItemID); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
