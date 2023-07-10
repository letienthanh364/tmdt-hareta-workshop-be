package usergin

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"hareta/common"
	userbiz "hareta/modules/user/biz"
	usermodel "hareta/modules/user/model"
	userstorage "hareta/modules/user/storage"
	"net/http"
)

func ChangePassword(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data usermodel.UserChangePassword
		if err := c.ShouldBind(&data); err != nil {
			panic(common.ErrInvalidRequest(err))
		}

		db := sc.MustGet(common.PluginGorm).(*gorm.DB)
		rdc := sc.MustGet(common.PluginRedis).(*redis.Client)
		store := userstorage.NewSQLStore(db)
		biz := userbiz.NewChangePasswordBiz(store)
		user := c.MustGet(common.CurrentUser).(*usermodel.User)

		if err := biz.ChangePassword(c.Request.Context(), user, &data, rdc); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, common.SimpleSuccessResponse("success"))
	}
}
