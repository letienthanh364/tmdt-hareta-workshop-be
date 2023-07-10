package itemimagegin

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"gorm.io/gorm"
	"hareta/common"
	imagestorage "hareta/modules/image/storage"
	itemimagebiz "hareta/modules/item_image/biz"
	itemimagemodel "hareta/modules/item_image/model"
	itemimagestorage "hareta/modules/item_image/storage"
	"net/http"
)

func Create(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data itemimagemodel.ItemCreate
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := sc.MustGet(common.PluginGorm).(*gorm.DB)

		store := itemimagestorage.NewSQLStore(db)
		imgStore := imagestorage.NewSQLStore(db)
		biz := itemimagebiz.NewCreateBiz(store, imgStore)
		res, err := biz.Create(c.Request.Context(), &data)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(res))
	}
}
