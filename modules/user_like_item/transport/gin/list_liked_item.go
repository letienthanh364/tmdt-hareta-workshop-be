package userlikeitemgin

import (
	"demo/common"
	component "demo/components"
	usermodel "demo/modules/user/model"
	userlikeitembiz "demo/modules/user_like_item/biz"
	userlikeitemstorage "demo/modules/user_like_item/storage"
	"github.com/gin-gonic/gin"
	"net/http"
)

func ListLikedItem(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data common.Paging
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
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
