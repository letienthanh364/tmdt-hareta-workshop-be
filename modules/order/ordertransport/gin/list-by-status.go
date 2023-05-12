package ordergin

import (
	"demo/common"
	component "demo/components"
	"demo/modules/order/orderbiz"
	"demo/modules/order/orderstorage"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func ListByStatus(appCtx component.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var paging *common.Paging
		status, err := strconv.Atoi(c.Query("status"))

		if err != nil {
			panic(err)
		}

		if err := c.ShouldBind(&paging); err != nil {
			panic(err)
		}
		store := orderstorage.NewSqlStore(appCtx.GetMainDBConnection())
		biz := orderbiz.NewListBiz(store)
		orders, err := biz.ListItem(c.Request.Context(), paging, map[string]interface{}{
			"status": status,
		})
		if err != nil {
			panic(err)
		}
		for _, order := range orders {
			order.GenUID(common.DbTypeOrder)
			for _, item := range *order.Item {
				item.Mask()
			}
		}

		c.JSON(http.StatusOK, common.SimpleSuccessResponse(orders))
	}
}
