package component

import (
	"demo/mailer"
	"demo/pubsub"
	"demo/redis/appredis"
	"go.mongodb.org/mongo-driver/mongo"
	"gorm.io/gorm"
)

type AppContext interface {
	GetMainDBConnection() *gorm.DB
	SecretKey() string
	GetPubsub() pubsub.Pubsub
	GetRedis() *appredis.Redis
	GetMongoDB() *mongo.Client
	GetMail() *mailer.MailSender
}

type appCtx struct {
	db        *gorm.DB
	secretKey string
	pb        pubsub.Pubsub
	redis     *appredis.Redis
	mongoDB   *mongo.Client
	mail      *mailer.MailSender
}

func NewAppContext(db *gorm.DB, secretKey string, pb pubsub.Pubsub, redis *appredis.Redis, mongoDB *mongo.Client, mail *mailer.MailSender) *appCtx {
	return &appCtx{db: db, secretKey: secretKey, pb: pb, redis: redis, mongoDB: mongoDB, mail: mail}
}

func (ctx *appCtx) GetMainDBConnection() *gorm.DB {
	return ctx.db
}
func (ctx *appCtx) SecretKey() string           { return ctx.secretKey }
func (ctx *appCtx) GetPubsub() pubsub.Pubsub    { return ctx.pb }
func (ctx *appCtx) GetRedis() *appredis.Redis   { return ctx.redis }
func (ctx *appCtx) GetMongoDB() *mongo.Client   { return ctx.mongoDB }
func (ctx *appCtx) GetMail() *mailer.MailSender { return ctx.mail }
