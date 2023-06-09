package userbiz

import (
	"context"
	"demo/common"
	"demo/mailer"
	usermodel "demo/modules/user/model"
	"fmt"
	"github.com/go-redis/redis/v8"
	"time"
)

type sendLinkStore interface {
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*usermodel.User, error)
}

type sendLinkBiz struct {
	store sendLinkStore
}

func NewSendLinkBiz(store sendLinkStore) *sendLinkBiz {
	return &sendLinkBiz{store: store}
}

func (biz *sendLinkBiz) SendLink(ctx context.Context, email string, mail *mailer.MailSender, rdc *redis.Client) error {
	user, err := biz.store.FindDataWithCondition(ctx, map[string]interface{}{"email": email})
	if err != nil {
		if err == common.RecordNotFound {
			return common.ErrEntityNotFound(usermodel.EntityName, err)
		}
		return common.ErrCannotGetEntity(usermodel.EntityName, err)
	}

	if user.Status == usermodel.StatusVerified {
		return usermodel.ErrEmailVerified
	}

	res, err := rdc.Exists(ctx, fmt.Sprintf("%s_%d", common.UserVerificationTime, user.Id)).Result()
	if err != nil {
		return common.ErrInternal(err)
	}
	if res == 1 {
		return usermodel.ErrWaitingForANewLink
	}

	link := common.GenSalt(15)

	tx := rdc.TxPipeline()
	tx.Set(ctx, fmt.Sprintf("%s_%s", common.UserVerification, link), fmt.Sprintf("%d", user.Id), time.Minute*5)
	tx.Set(ctx, fmt.Sprintf("%s_%d", common.UserVerificationTime, user.Id), "1", time.Minute)
	_, err = tx.Exec(ctx)
	if err != nil {
		return common.ErrInternal(err)
	}

	data := mailer.Mail{
		Subject:  "Your verification link for hareta",
		Body:     fmt.Sprintf("Click this link to verify your email: <a href='http://localhost:8080/check-verification-code/%s'>Link</a>", link),
		Receiver: email,
	}
	if err := mail.SendMail(data); err != nil {
		return err
	}
	return nil
}
