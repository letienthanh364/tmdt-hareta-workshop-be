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

type DeleteOneParam struct {
	ItemID string `json:"item_id"`
}

func DeleteOneItem(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data DeleteOneParam
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := cartstorage.NewSqlStore(db)
		biz := cartbiz.NewDeleteOneBiz(store)

		user := c.MustGet("user").(*usermodel.UserModel)
		if err := biz.DeleteOne(c.Request.Context(), user.Id, data.ItemID); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
