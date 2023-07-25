package itemimagegin

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"github.com/leductoan3082004/go-sdk/appCommon"
	"github.com/leductoan3082004/go-sdk/plugin/aws"
	"gorm.io/gorm"
	"hareta/common"
	imagestorage "hareta/modules/image/storage"
	itemstorage "hareta/modules/item/storage"
	itemimagebiz "hareta/modules/item_image/biz"
	itemimagestorage "hareta/modules/item_image/storage"
	"net/http"
)

func AddImages(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		form, err := c.MultipartForm()
		if err != nil {
			panic(err)
		}
		id := c.PostForm("id")
		files := form.File["file"]

		fileName := make([]string, len(files))
		dataBytes := make([][]byte, len(fileName))

		for i := range files {
			fileName[i] = files[i].Filename
			img, err := files[i].Open()
			if err != nil {
				panic(appCommon.ErrInvalidRequest(err))
			}
			defer img.Close()
			dataBytes[i] = make([]byte, files[i].Size)
			if _, err := img.Read(dataBytes[i]); err != nil {
				panic(common.ErrInternal(err))
			}
		}

		db := sc.MustGet(common.PluginGorm).(*gorm.DB)
		db = db.Begin()
		store := itemimagestorage.NewSQLStore(db)
		imgStore := imagestorage.NewSQLStore(db)
		s3 := sc.MustGet(common.PluginAws).(aws.S3)
		itemStore := itemstorage.NewSQLStore(db)
		biz := itemimagebiz.NewAddBiz(store, imgStore, s3, itemStore)
		res, err := biz.Add(c.Request.Context(), dataBytes, fileName, id)

		if err != nil {
			db.Rollback()
			panic(err)
		}
		if err := db.Commit().Error; err != nil {
			panic(common.ErrInternal(err))
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(res))
	}
}
