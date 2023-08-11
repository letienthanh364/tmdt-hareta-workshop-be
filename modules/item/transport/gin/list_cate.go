package itemgin

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"gorm.io/gorm"
	"hareta/common"
	itembiz "hareta/modules/item/biz"
	itemstorage "hareta/modules/item/storage"
	"net/http"
)

func ListCategory(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		db := sc.MustGet(common.PluginGorm).(*gorm.DB)
		store := itemstorage.NewSQLStore(db)
		biz := itembiz.NewListCategoryBiz(store)
		res, err := biz.ListCategory(c.Request.Context())
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(res))
	}
}
