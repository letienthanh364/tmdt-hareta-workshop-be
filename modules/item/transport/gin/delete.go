package itemgin

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"github.com/leductoan3082004/go-sdk/plugin/aws"
	"gorm.io/gorm"
	"hareta/appCommon"
	imagestorage "hareta/modules/image/storage"
	itembiz "hareta/modules/item/biz"
	itemmodel "hareta/modules/item/model"
	itemstorage "hareta/modules/item/storage"
	itemimagestorage "hareta/modules/item_image/storage"
	userlikeitemstorage "hareta/modules/user_like_item/storage"
	"net/http"
)

func Delete(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data itemmodel.ItemDelete
		if err := c.ShouldBind(&data); err != nil {
			panic(appCommon.ErrInvalidRequest(err))
		}
		db := sc.MustGet(appCommon.PluginGorm).(*gorm.DB)
		store := itemstorage.NewSQLStore(db)
		itemImageStore := itemimagestorage.NewSQLStore(db)
		s3 := sc.MustGet(appCommon.PluginAws).(aws.S3)
		itemLikeStore := userlikeitemstorage.NewSQLStore(db)
		imageStore := imagestorage.NewSQLStore(db)
		biz := itembiz.NewDeleteBiz(store, itemImageStore, itemLikeStore, imageStore, s3)

		db = db.Begin()
		if err := biz.Delete(c.Request.Context(), &data); err != nil {
			db.Rollback()
			panic(err)
		}
		if err := db.Commit().Error; err != nil {
			panic(appCommon.ErrInternal(err))
		}
		c.JSON(http.StatusOK, appCommon.SimpleSuccessResponse("success"))
	}
}
