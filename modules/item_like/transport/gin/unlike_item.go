package itemlikegin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/item_like/itemlikebiz"
	"demo/modules/item_like/itemlikestore"
	"demo/modules/user/usermodel"
	"github.com/gin-gonic/gin"
	"net/http"
)

type dataUnlikeItem struct {
	ItemID int `json:"item_id"`
}

func UserUnlikeItem(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data dataUnlikeItem
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}

		db := appCtx.GetMainDBConnection()
		store := itemlikestore.NewSqlStore(db)
		biz := itemlikebiz.NewUnlikeItemBiz(store)
		user := c.MustGet(common.CurrentUser).(*usermodel.UserModel)
		if err := biz.UnLikeItem(c.Request.Context(), user.Id, data.ItemID); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
