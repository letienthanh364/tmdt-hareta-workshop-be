package main

import (
	"context"
	"demo/common"
	component "demo/components"
	"demo/mailer"
	"demo/middleware"
	cartgin "demo/modules/cart/carttransport/gin"
	itemgin "demo/modules/item/itemtransport/gin"
	usergin "demo/modules/user/transport/gin"
	"demo/pubsub/pblocal"
	"demo/redis/appredis"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
	"net/http"
	"os"
)

func main() {
	dsn := os.Getenv("DBConnectionString")
	secretKey := os.Getenv("SecretKey")

	mongodb, err := mongo.Connect(context.TODO(), options.Client().ApplyURI(os.Getenv("MongoDBString")))
	defer func() {
		if err = mongodb.Disconnect(context.TODO()); err != nil {
			panic(err)
		}
	}()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatalln(err)
	}

	db = db.Debug()
	mail := mailer.NewMailSender(common.Host, common.Port)
	if err := runService(db, secretKey, mongodb, mail); err != nil {
		log.Fatalln(err)
	}

}

func runService(db *gorm.DB, secretKey string, mongoDB *mongo.Client, mail *mailer.MailSender) error {
	redis := appredis.NewRedis(common.RedisPort, "", 0)
	appCtx := component.NewAppContext(db, secretKey, pblocal.NewPubSub(), redis, mongoDB, mail)
	r := gin.Default()

	r.Use(middleware.Recover(appCtx), middleware.AllowCORS(), middleware.RateLimit(appCtx))
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	r.GET("/profile/:id", usergin.GetProfile(appCtx))
	r.POST("/register", usergin.Register(appCtx))
	r.POST("/login", usergin.Login(appCtx))
	r.POST("/get-new-access-token", usergin.GetNewAccessToken(appCtx))
	r.GET("/verifyAccount/:slug", usergin.VerifyAccount(appCtx))
	r.POST("/SendLinkVerifyAccount", usergin.SendLinkVerifyAccount(appCtx))
	r.GET("/passwordRecovery/:slug", usergin.VerifyForgotPasswordSlug(appCtx))
	r.POST("/passwordRecovery/:slug", usergin.ForgotPassword(appCtx))
	r.POST("/GetLinkPasswordRecovery", usergin.SendPasswordRecoveryLink(appCtx))
	r.POST("/list-item", itemgin.ListItem(appCtx))

	v1 := r.Group("/v1", middleware.RequiredAuth(appCtx))
	v1.POST("/change-password", usergin.ChangePassword(appCtx))

	// list item

	// cart item
	UserCart := v1.Group("/user/cart")
	UserCart.POST("/delete-one-item", cartgin.DeleteOneItem(appCtx))
	UserCart.POST("/add-cart-item", cartgin.Add(appCtx))
	UserCart.POST("/delete-cart-item", cartgin.Delete(appCtx))
	UserCart.GET("/list-cart-item", cartgin.List(appCtx))

	//admin only
	Admin := v1.Group("/admin", middleware.AdminAuthorize(appCtx))
	Admin.POST("/add-item", itemgin.Create(appCtx))
	Admin.POST("/delete-item", itemgin.Delete(appCtx))
	Admin.GET("/list-user", usergin.ListUsers(appCtx))
	return r.Run()
}
