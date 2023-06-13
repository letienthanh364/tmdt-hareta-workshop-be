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

func Delete(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data itemimagemodel.ItemDelete
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		store := itemimagestorage.NewSQLStore(appCtx.GetMainDBConnection())
		biz := itemimagebiz.NewDeleteBiz(store)
		if err := biz.Delete(c.Request.Context(), &data); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
