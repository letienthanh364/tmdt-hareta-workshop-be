package cartgin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/cart/cartbiz"
	"demo/modules/cart/cartmodel"
	"demo/modules/cart/cartstorage"
	"demo/modules/user/usermodel"
	"github.com/gin-gonic/gin"
	"net/http"
)

type DataAdd struct {
	ItemID int `json:"item_id"`
}

func Add(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data DataAdd
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := cartstorage.NewSqlStore(db)
		biz := cartbiz.NewCreateBiz(store)
		user := c.MustGet(common.CurrentUser).(*usermodel.UserModel)

		item := cartmodel.CartModel{
			UserID:   user.Id,
			ItemID:   data.ItemID,
			Quantity: 1,
			Item:     nil,
		}
		if err := biz.Create(c.Request.Context(), &item); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
