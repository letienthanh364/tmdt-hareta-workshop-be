package imagegin

import (
	"demo/common"
	component "demo/components"
	uploadbiz "demo/modules/image/biz"
	imagestorage "demo/modules/image/storage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func UpLoadImage(appCtx component.AppContext) gin.HandlerFunc {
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

		store := imagestorage.NewSQLStore(appCtx.GetMainDBConnection())
		imgStore := appCtx.UploadProvider()
		biz := uploadbiz.NewUploadBiz(store, imgStore)
		data, err := biz.Upload(c.Request.Context(), dataBytes, file.Filename)

		if err != nil {
			panic(err)
		}

		c.JSON(http.StatusOK, common.SimpleSuccessResponse(data))
	}
}
