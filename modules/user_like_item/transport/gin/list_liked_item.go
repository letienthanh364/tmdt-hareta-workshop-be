package userlikeitemgin

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"gorm.io/gorm"
	"hareta/common"
	usermodel "hareta/modules/user/model"
	userlikeitembiz "hareta/modules/user_like_item/biz"
	userlikeitemstorage "hareta/modules/user_like_item/storage"
	"net/http"
)

func ListLikedItem(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data common.Paging
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := sc.MustGet(common.PluginGorm).(*gorm.DB)
		store := userlikeitemstorage.NewSQLStore(db)
		biz := userlikeitembiz.NewListLikedItemBiz(store)
		user := c.MustGet(common.CurrentUser).(*usermodel.User)

		res, err := biz.ListLikedItem(c.Request.Context(), user, &data)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.NewSuccessResponse(res, data, nil))
	}
}
