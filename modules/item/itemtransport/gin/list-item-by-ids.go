package itemgin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/item/itembiz"
	"demo/modules/item/itemstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func ListItemByIds(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		type DataType struct {
			Ids []string `json:"ids"`
		}

		var data DataType
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}

		db := appCtx.GetMainDBConnection()
		store := itemstorage.NewSqlStore(db)
		biz := itembiz.NewListByIdsBiz(store)
		items, err := biz.ListItemByIds(c.Request.Context(), data.Ids)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(items))
	}
}
