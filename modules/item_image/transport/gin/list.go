package itemimagegin

import (
	"demo/common"
	component "demo/components"
	itemimagebiz "demo/modules/item_image/biz"
	itemimagemodel "demo/modules/item_image/model"
	itemimagestorage "demo/modules/item_image/storage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func List(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data itemimagemodel.ItemList
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		store := itemimagestorage.NewSQLStore(appCtx.GetMainDBConnection())
		biz := itemimagebiz.NewListBiz(store)
		res, err := biz.List(c.Request.Context(), &data)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.NewSuccessResponse(res, data.Paging, nil))
	}
}
