package itemimagegin

import (
	"demo/common"
	component "demo/components"
	imagestorage "demo/modules/image/storage"
	itemimagebiz "demo/modules/item_image/biz"
	itemimagemodel "demo/modules/item_image/model"
	itemimagestorage "demo/modules/item_image/storage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Create(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data itemimagemodel.ItemCreate
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		store := itemimagestorage.NewSQLStore(appCtx.GetMainDBConnection())
		imgStore := imagestorage.NewSQLStore(appCtx.GetMainDBConnection())
		biz := itemimagebiz.NewCreateBiz(store, imgStore)
		res, err := biz.Create(c.Request.Context(), &data)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(res))
	}
}
