package itemimagegin

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"github.com/leductoan3082004/go-sdk/plugin/aws"
	"gorm.io/gorm"
	"hareta/common"
	uploadbiz "hareta/modules/image/biz"
	imagestorage "hareta/modules/image/storage"
	itemimagebiz "hareta/modules/item_image/biz"
	itemimagemodel "hareta/modules/item_image/model"
	itemimagestorage "hareta/modules/item_image/storage"
	"net/http"
)

func Create(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, err := c.FormFile("file")

		if err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		img, err := file.Open()
		defer img.Close()
		dataBytes := make([]byte, file.Size)
		if _, err := img.Read(dataBytes); err != nil {
			panic(common.ErrInternal(err))
		}

		var itemId string
		itemId = c.PostForm("id")
		db := sc.MustGet(common.PluginGorm).(*gorm.DB)
		s3 := sc.MustGet(common.PluginAws).(aws.S3)
		imgStore := imagestorage.NewSQLStore(db)
		imageBiz := uploadbiz.NewUploadBiz(imgStore, s3)

		imageId, err := imageBiz.Upload(c.Request.Context(), dataBytes, file.Filename)
		if err != nil {
			panic(err)
		}
		imageId.Mask(false)
		createData := itemimagemodel.ItemCreate{
			ItemId:  itemId,
			ImageId: imageId.FakeId.String(),
		}

		store := itemimagestorage.NewSQLStore(db)
		biz := itemimagebiz.NewCreateBiz(store, imgStore)
		res, err := biz.Create(c.Request.Context(), &createData)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(res))
	}
}
