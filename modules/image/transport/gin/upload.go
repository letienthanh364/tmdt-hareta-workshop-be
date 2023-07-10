package imagegin

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"github.com/leductoan3082004/go-sdk/plugin/aws"
	"gorm.io/gorm"
	"hareta/common"
	uploadbiz "hareta/modules/image/biz"
	imagestorage "hareta/modules/image/storage"
	"net/http"
)

func UpLoadImage(sc goservice.ServiceContext) gin.HandlerFunc {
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

		db := sc.MustGet(common.PluginGorm).(*gorm.DB)
		store := imagestorage.NewSQLStore(db)
		uploadProvider := sc.MustGet(common.PluginAws).(aws.S3)

		biz := uploadbiz.NewUploadBiz(store, uploadProvider)
		data, err := biz.UploadImage(c.Request.Context(), dataBytes, file.Filename)

		if err != nil {
			panic(err)
		}

		c.JSON(http.StatusOK, common.SimpleSuccessResponse(data))
	}
}
