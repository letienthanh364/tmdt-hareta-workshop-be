package component

import (
	"demo/pubsub"
	"demo/redis/cache"
	"go.mongodb.org/mongo-driver/mongo"
	"gorm.io/gorm"
)

type AppContext interface {
	GetMainDBConnection() *gorm.DB
	SecretKey() string
	GetPubsub() pubsub.Pubsub
	GetCache() *cache.Cache
}

type appCtx struct {
	db        *gorm.DB
	secretKey string
	pb        pubsub.Pubsub
	cache     *cache.Cache
	mongoDB   *mongo.Client
}

func NewAppContext(db *gorm.DB, secretKey string, pb pubsub.Pubsub, cache *cache.Cache, mongoDB *mongo.Client) *appCtx {
	return &appCtx{db: db, secretKey: secretKey, pb: pb, cache: cache, mongoDB: mongoDB}
}

func (ctx *appCtx) GetMainDBConnection() *gorm.DB {
	return ctx.db
}
func (ctx *appCtx) SecretKey() string         { return ctx.secretKey }
func (ctx *appCtx) GetPubsub() pubsub.Pubsub  { return ctx.pb }
func (ctx *appCtx) GetCache() *cache.Cache    { return ctx.cache }
func (ctx *appCtx) GetMongoDB() *mongo.Client { return ctx.mongoDB }
