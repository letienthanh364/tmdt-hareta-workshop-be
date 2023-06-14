package itemgin

import (
	"demo/common"
	component "demo/components"
	imagestorage "demo/modules/image/storage"
	itembiz "demo/modules/item/biz"
	itemmodel "demo/modules/item/model"
	itemstorage "demo/modules/item/storage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Create(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data itemmodel.ItemCreate
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := itemstorage.NewSQLStore(db)
		imgStore := imagestorage.NewSQLStore(db)
		biz := itembiz.NewCreateBiz(store, imgStore)
		res, err := biz.Create(c.Request.Context(), &data)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(res))
	}
}
