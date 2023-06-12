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

func Update(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data itemmodel.ItemUpdate
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := itemstorage.NewSQLStore(db)
		biz := itembiz.NewUpdateBiz(store)
		if err := biz.Update(c.Request.Context(), &data); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
