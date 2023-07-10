package handlers

import (
	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"gorm.io/gorm"
	"hareta/common"
	"hareta/middleware"
	cartgin "hareta/modules/cart/transport/gin"
	imagegin "hareta/modules/image/transport/gin"
	itemgin "hareta/modules/item/transport/gin"
	itemimagegin "hareta/modules/item_image/transport/gin"
	userstorage "hareta/modules/user/storage"
	usergin "hareta/modules/user/transport/gin"
	userlikeitemgin "hareta/modules/user_like_item/transport/gin"
	"net/http"
)

func MainRoute(r *gin.Engine, sc goservice.ServiceContext) {

	r.Use(middleware.Recover(sc), middleware.AllowCORS(), middleware.RateLimit(sc))
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.POST("/register", usergin.Register(sc))

	r.POST("/login", usergin.Login(sc))
	r.POST("/send-verification-code", usergin.SendLink(sc))

	r.GET("/check-verification-code/:id", usergin.CheckLink(sc))

	db := sc.MustGet(common.PluginGorm).(*gorm.DB)
	store := userstorage.NewSQLStore(db)
	image := r.Group("/image", middleware.RequiredAuth(sc, store), middleware.RequiredAdminAuth(sc))
	{
		image.POST("/upload", imagegin.UpLoadImage(sc))
	}

	Auth := r.Group("/auth", middleware.RequiredAuth(sc, store))
	{
		Auth.GET("/", usergin.GetMe(sc))
		Auth.POST("/change-password", usergin.ChangePassword(sc))
	}

	AuthItem := Auth.Group("/item", middleware.RequiredAdminAuth(sc))
	{
		AuthItem.POST("/", itemgin.Create(sc))
		AuthItem.PUT("/", itemgin.Update(sc))
	}

	ItemImage := Auth.Group("/item-image")
	{
		ItemImage.POST("/", itemimagegin.Create(sc))
		ItemImage.GET("/", itemimagegin.List(sc))
		ItemImage.DELETE("/", itemimagegin.Delete(sc))
	}

	Item := r.Group("/item")
	{
		Item.POST("/", itemgin.List(sc))
	}

	Cart := Auth.Group("/cart")
	{
		Cart.POST("/", cartgin.Create(sc))
		Cart.DELETE("/", cartgin.Delete(sc))
		Cart.GET("/", cartgin.List(sc))
		Cart.PUT("/", cartgin.Update(sc))
	}

	UserLikeItem := Auth.Group("/user-like-item")
	{
		UserLikeItem.POST("/", userlikeitemgin.Create(sc))
		UserLikeItem.DELETE("/", userlikeitemgin.Delete(sc))
		UserLikeItem.GET("/", userlikeitemgin.ListLikedItem(sc))
	}
}
