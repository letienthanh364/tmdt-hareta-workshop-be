package main

import (
	"context"
	"demo/common"
	component "demo/components"
	"demo/middleware"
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

	if err := runService(db, secretKey, mongodb); err != nil {
		log.Fatalln(err)
	}
}

func runService(db *gorm.DB, secretKey string, mongoDB *mongo.Client) error {
	redis := appredis.NewRedis(common.RedisPort, "", 0)
	appCtx := component.NewAppContext(db, secretKey, pblocal.NewPubSub(), redis, mongoDB)
	r := gin.Default()
	r.Use(middleware.Recover(appCtx), middleware.AllowCORS())
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	r.POST("/password-recovery", usergin.SendRefreshPassCode(appCtx))
	r.POST("/verify-password-recovery", usergin.VerifyRefreshPasscode(appCtx))
	r.POST("/register", usergin.Register(appCtx))
	r.POST("/login", usergin.Login(appCtx))
	r.POST("/verify-email", usergin.VerifyEmail(appCtx))
	r.POST("/send-verify-code", usergin.SendVerifyCode(appCtx))
	r.POST("/get-new-access-token", usergin.GetNewAccessToken(appCtx))

	v1 := r.Group("/v1", middleware.RequiredAuth(appCtx))
	v1.POST("/change-password", usergin.ChangePassword(appCtx))
	return r.Run()
}
