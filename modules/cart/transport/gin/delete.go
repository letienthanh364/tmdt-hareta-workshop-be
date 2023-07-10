package cartgin

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"gorm.io/gorm"
	"hareta/common"
	cartbiz "hareta/modules/cart/biz"
	cartmodel "hareta/modules/cart/model"
	cartstorage "hareta/modules/cart/storage"
	usermodel "hareta/modules/user/model"
	"net/http"
)

func Delete(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data cartmodel.CartDelete
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}
		db := sc.MustGet(common.PluginGorm).(*gorm.DB)
		store := cartstorage.NewSQLStore(db)
		biz := cartbiz.NewDeleteBiz(store)
		user := c.MustGet(common.CurrentUser).(*usermodel.User)
		err := biz.Delete(c.Request.Context(), user, &data)
		if err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
