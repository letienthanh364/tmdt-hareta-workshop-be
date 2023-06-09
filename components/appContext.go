package component

import (
	"demo/components/uploadprovider"
	"demo/mailer"
	"demo/pubsub"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

type AppContext interface {
	GetMainDBConnection() *gorm.DB
	SecretKey() string
	GetPubsub() pubsub.Pubsub
	GetRedis() *redis.Client
	GetMail() *mailer.MailSender
	UploadProvider() uploadprovider.UploadProvider
}

type appCtx struct {
	db             *gorm.DB
	secretKey      string
	pb             pubsub.Pubsub
	redis          *redis.Client
	mail           *mailer.MailSender
	uploadprovider uploadprovider.UploadProvider
}

func NewAppContext(db *gorm.DB, secretKey string, pb pubsub.Pubsub, redis *redis.Client, mail *mailer.MailSender, uploadprovider uploadprovider.UploadProvider) *appCtx {
	return &appCtx{db: db, secretKey: secretKey, pb: pb, redis: redis, mail: mail, uploadprovider: uploadprovider}
}

func (ctx *appCtx) GetMainDBConnection() *gorm.DB {
	return ctx.db
}
func (ctx *appCtx) SecretKey() string                             { return ctx.secretKey }
func (ctx *appCtx) GetPubsub() pubsub.Pubsub                      { return ctx.pb }
func (ctx *appCtx) GetRedis() *redis.Client                       { return ctx.redis }
func (ctx *appCtx) GetMail() *mailer.MailSender                   { return ctx.mail }
func (ctx *appCtx) UploadProvider() uploadprovider.UploadProvider { return ctx.uploadprovider }
