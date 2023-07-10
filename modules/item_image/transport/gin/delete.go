package itemimagegin

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"gorm.io/gorm"
	"hareta/common"
	itemimagebiz "hareta/modules/item_image/biz"
	itemimagemodel "hareta/modules/item_image/model"
	itemimagestorage "hareta/modules/item_image/storage"
	"net/http"
)

func Delete(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data itemimagemodel.ItemDelete
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := sc.MustGet(common.PluginGorm).(*gorm.DB)

		store := itemimagestorage.NewSQLStore(db)
		biz := itemimagebiz.NewDeleteBiz(store)
		if err := biz.Delete(c.Request.Context(), &data); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
