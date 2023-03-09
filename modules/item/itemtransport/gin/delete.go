package itemgin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/item/itembiz"
	"demo/modules/item/itemstorage"
	"github.com/gin-gonic/gin"
	"net/http"
)

type DeleteData struct {
	ID string `json:"id"`
}

func Delete(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data DeleteData
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := appCtx.GetMainDBConnection()
		store := itemstorage.NewSqlStore(db)
		biz := itembiz.NewDeleteBiz(store)

		uid, err := common.FromBase58(data.ID)
		if err != nil {
			panic(err)
		}
		if err := biz.Delete(c.Request.Context(), uid.GetLocalID()); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
