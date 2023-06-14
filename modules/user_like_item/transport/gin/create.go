package userlikeitemgin

import (
	"demo/common"
	component "demo/components"
	itemstorage "demo/modules/item/storage"
	usermodel "demo/modules/user/model"
	userlikeitembiz "demo/modules/user_like_item/biz"
	userlikeitemmodel "demo/modules/user_like_item/model"
	userlikeitemstorage "demo/modules/user_like_item/storage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Create(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data userlikeitemmodel.UserLikeItemCreate
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := userlikeitemstorage.NewSQLStore(db)
		itemStore := itemstorage.NewSQLStore(db)
		biz := userlikeitembiz.NewLikeBiz(store, itemStore)
		user := c.MustGet(common.CurrentUser).(*usermodel.User)

		if err := biz.Like(c.Request.Context(), user, &data); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
