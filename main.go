package main

import (
	"context"
	"demo/common"
	component "demo/components"
	"demo/components/uploadprovider"
	"demo/mailer"
	"demo/middleware"
	cartgin "demo/modules/cart/carttransport/gin"
	itemgin "demo/modules/item/itemtransport/gin"
	itemlikegin "demo/modules/item_like/transport/gin"
	ordergin "demo/modules/order/ordertransport/gin"
	uploadgin "demo/modules/upload/transport/gin"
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

	s3BucketName := os.Getenv("S3BucketName")
	s3Region := os.Getenv("S3Region")
	s3ApiKey := os.Getenv("S3ApiKey")
	s3SecretKey := os.Getenv("S3SecretKey")
	s3Domain := os.Getenv("S3Domain")

	upload := uploadprovider.NewS3Provider(s3BucketName, s3Region, s3ApiKey, s3SecretKey, s3Domain)
	if err := runService(db, secretKey, mongodb, mail, upload); err != nil {
		log.Fatalln(err)
	}

}

func runService(db *gorm.DB, secretKey string, mongoDB *mongo.Client, mail *mailer.MailSender, upload uploadprovider.UploadProvider) error {
	redis := appredis.NewRedis(os.Getenv("RedisPort"), "", 0)
	appCtx := component.NewAppContext(db, secretKey, pblocal.NewPubSub(), redis, mongoDB, mail, upload)
	r := gin.Default()

	r.Use(middleware.Recover(appCtx), middleware.AllowCORS(), middleware.RateLimit(appCtx), middleware.IpCaching(appCtx))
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
	// user
	v1.POST("/change-password", usergin.ChangePassword(appCtx))
	v1.POST("/like-item", itemlikegin.UserLikeItem(appCtx))
	v1.POST("/unlike-item", itemlikegin.UserUnlikeItem(appCtx))
	v1.GET("/list-item-by-ids", itemgin.ListItemByIds(appCtx)) // untest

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
	Admin.POST("/upload-image", uploadgin.UpLoadImage(appCtx))
	Admin.POST("/upload-image-for-item", itemgin.ImageUpload(appCtx))
	Admin.POST("/delete-image-for-item", itemgin.ImageDelete(appCtx))
	Admin.GET("/list-orders-by-status", ordergin.ListByStatus(appCtx)) // untest
	return r.Run()
}
