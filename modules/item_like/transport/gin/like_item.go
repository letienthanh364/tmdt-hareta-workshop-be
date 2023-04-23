package itemlikegin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/item_like/itemlikebiz"
	"demo/modules/item_like/itemlikestore"
	"github.com/gin-gonic/gin"
	"net/http"
)

type dataLikeItem struct {
	UserID int `json:"user_id"`
	ItemID int `json:"item_id"`
}

func UserLikeItem(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data dataLikeItem
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}

		db := appCtx.GetMainDBConnection()
		store := itemlikestore.NewSqlStore(db)
		biz := itemlikebiz.NewLikeItemBiz(store)
		if err := biz.LikeItem(c.Request.Context(), data.UserID, data.ItemID); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
