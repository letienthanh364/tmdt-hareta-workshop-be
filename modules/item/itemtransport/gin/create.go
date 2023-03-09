package itemgin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/item/itembiz"
	"demo/modules/item/itemmodel"
	"demo/modules/item/itemstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Create(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data itemmodel.ItemModel
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := itemstorage.NewSqlStore(db)
		biz := itembiz.NewCreateBiz(store)
		if err := biz.Create(c.Request.Context(), &data); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
