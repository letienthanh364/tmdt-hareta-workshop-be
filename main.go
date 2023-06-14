package main

import (
	"context"
	"demo/common"
	component "demo/components"
	"demo/components/uploadprovider"
	"demo/mailer"
	"demo/middleware"
	cartgin "demo/modules/cart/transport/gin"
	imagegin "demo/modules/image/transport/gin"
	itemgin "demo/modules/item/transport/gin"
	itemimagegin "demo/modules/item_image/transport/gin"
	userstorage "demo/modules/user/storage"
	usergin "demo/modules/user/transport/gin"
	userlikeitemgin "demo/modules/user_like_item/transport/gin"
	"demo/pubsub/pblocal"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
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
	mail := mailer.NewMailSender(common.Host, common.Port, os.Getenv("username"), os.Getenv("password"))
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
	rdc := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
	})
	if res := rdc.Ping(context.Background()); res.Err() != nil {
		log.Fatalln(res.Err())
	}
	appCtx := component.NewAppContext(db, secretKey, pblocal.NewPubSub(), rdc, mail, upload)
	r := gin.Default()

	r.Use(middleware.Recover(appCtx), middleware.AllowCORS())
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.POST("/register", usergin.Register(appCtx))
	r.POST("/login", usergin.Login(appCtx))
	r.POST("/send-verification-code", usergin.SendLink(appCtx))
	r.GET("/check-verification-code/:id", usergin.CheckLink(appCtx))
	store := userstorage.NewSQLStore(appCtx.GetMainDBConnection())

	image := r.Group("/image", middleware.RequiredAuth(appCtx, store), middleware.RequiredAdminAuth(appCtx))
	{
		image.POST("/upload", imagegin.UpLoadImage(appCtx))
	}

	Auth := r.Group("/auth", middleware.RequiredAuth(appCtx, store))
	{
		Auth.GET("/", usergin.GetMe(appCtx))
		Auth.POST("/change-password", usergin.ChangePassword(appCtx))
	}

	AuthItem := Auth.Group("/item", middleware.RequiredAdminAuth(appCtx))
	{
		AuthItem.POST("/", itemgin.Create(appCtx))
		AuthItem.PUT("/", itemgin.Update(appCtx))
	}

	ItemImage := Auth.Group("/item-image")
	{
		ItemImage.POST("/", itemimagegin.Create(appCtx))
		ItemImage.GET("/", itemimagegin.List(appCtx))
		ItemImage.DELETE("/", itemimagegin.Delete(appCtx))
	}

	Item := r.Group("/item")
	{
		Item.POST("/", itemgin.List(appCtx))
	}

	Cart := Auth.Group("/cart")
	{
		Cart.POST("/", cartgin.Create(appCtx))
		Cart.DELETE("/", cartgin.Delete(appCtx))
		Cart.GET("/", cartgin.List(appCtx))
		Cart.PUT("/", cartgin.Update(appCtx))
	}

	UserLikeItem := Auth.Group("/user-like-item")
	{
		UserLikeItem.POST("/", userlikeitemgin.Create(appCtx))
		UserLikeItem.DELETE("/", userlikeitemgin.Delete(appCtx))
		UserLikeItem.GET("/", userlikeitemgin.ListLikedItem(appCtx))
	}
	return r.Run()
}
