package itemgin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/item/itembiz"
	"demo/modules/item/itemstorage"
	"demo/modules/user/usermodel"
	"github.com/gin-gonic/gin"
	"net/http"
)

func ListItem(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var paging common.Paging
		if err := c.ShouldBind(&paging); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := itemstorage.NewSqlStore(db)
		biz := itembiz.NewLIstBiz(store)
		user := c.MustGet(common.CurrentUser).(*usermodel.UserModel)

		items, err := biz.ListItem(c.Request.Context(), &paging, user.Role)

		if err != nil {
			panic(err)
		}

		c.JSON(http.StatusOK, common.SimpleSuccessResponse(items))
	}
}
