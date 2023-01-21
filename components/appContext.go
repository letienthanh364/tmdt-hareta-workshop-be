package component

import (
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
}

type appCtx struct {
	db        *gorm.DB
	secretKey string
	pb        pubsub.Pubsub
	redis     *appredis.Redis
	mongoDB   *mongo.Client
}

func NewAppContext(db *gorm.DB, secretKey string, pb pubsub.Pubsub, redis *appredis.Redis, mongoDB *mongo.Client) *appCtx {
	return &appCtx{db: db, secretKey: secretKey, pb: pb, redis: redis, mongoDB: mongoDB}
}

func (ctx *appCtx) GetMainDBConnection() *gorm.DB {
	return ctx.db
}
func (ctx *appCtx) SecretKey() string         { return ctx.secretKey }
func (ctx *appCtx) GetPubsub() pubsub.Pubsub  { return ctx.pb }
func (ctx *appCtx) GetRedis() *appredis.Redis { return ctx.redis }
func (ctx *appCtx) GetMongoDB() *mongo.Client { return ctx.mongoDB }
