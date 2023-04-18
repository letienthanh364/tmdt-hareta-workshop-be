package itemgin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/item/itembiz"
	"demo/modules/item/itemstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

type ImageDeleteType struct {
	Image *common.Image `json:"image"`
	Id    int           `json:"id"`
}

func ImageDelete(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data ImageUploadType
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}

		db := appCtx.GetMainDBConnection()
		store := itemstorage.NewSqlStore(db)
		biz := itembiz.NewImageDeleteBiz(store)
		if err := biz.DeleteImage(c.Request.Context(), data.Id, data.Image); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("Delete image successfully"))
	}
}
