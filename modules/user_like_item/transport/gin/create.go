package userlikeitemgin

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"gorm.io/gorm"
	"hareta/common"
	itemstorage "hareta/modules/item/storage"
	usermodel "hareta/modules/user/model"
	userlikeitembiz "hareta/modules/user_like_item/biz"
	userlikeitemmodel "hareta/modules/user_like_item/model"
	userlikeitemstorage "hareta/modules/user_like_item/storage"
	"net/http"
)

func Create(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data userlikeitemmodel.UserLikeItemCreate
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := sc.MustGet(common.PluginGorm).(*gorm.DB)
		db = db.Begin()
		store := userlikeitemstorage.NewSQLStore(db)
		itemStore := itemstorage.NewSQLStore(db)
		biz := userlikeitembiz.NewLikeBiz(store, itemStore)
		user := c.MustGet(common.CurrentUser).(*usermodel.User)

		if err := biz.Like(c.Request.Context(), user, &data); err != nil {
			db.Rollback()
			panic(err)
		}
		if err := db.Commit().Error; err != nil {
			panic(common.ErrInternal(err))
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
