package itemgin

import (
	"demo/common"
	component "demo/components"
	itembiz "demo/modules/item/biz"
	itemmodel "demo/modules/item/model"
	itemstorage "demo/modules/item/storage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func List(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data itemmodel.ItemList
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := itemstorage.NewSQLStore(db)
		biz := itembiz.NewListBiz(store)
		res, err := biz.List(c.Request.Context(), &data.Paging, &data)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.NewSuccessResponse(res, &data.Paging, nil))
	}
}
