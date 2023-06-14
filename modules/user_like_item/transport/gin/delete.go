package userlikeitemgin

import (
	"demo/common"
	component "demo/components"
	usermodel "demo/modules/user/model"
	userlikeitembiz "demo/modules/user_like_item/biz"
	userlikeitemmodel "demo/modules/user_like_item/model"
	userlikeitemstorage "demo/modules/user_like_item/storage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Delete(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data userlikeitemmodel.UserLikeItemDelete
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := userlikeitemstorage.NewSQLStore(db)
		biz := userlikeitembiz.NewDeleteBiz(store)
		user := c.MustGet(common.CurrentUser).(*usermodel.User)

		if err := biz.Delete(c.Request.Context(), user, &data); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
