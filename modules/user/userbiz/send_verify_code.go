package userbiz

import (
	"context"
	"demo/common"
	"demo/mailer"
	"demo/modules/user/usermodel"
	"fmt"
	"time"
)

type SendCodeStorage interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}

type SendCodeBiz struct {
	store SendCodeStorage
}

func NewSendCodeBiz(store SendCodeStorage) *SendCodeBiz {
	return &SendCodeBiz{
		store: store,
	}
}
func (biz *SendCodeBiz) SendVerifyCode(ctx context.Context, email string) error {
	user, err := biz.store.Find(ctx, map[string]interface{}{"email": email})
	if err != nil || user == nil {
		return common.ErrEntityNotFound(usermodel.EntityName, err)
	}
	if user.Verified {
		return usermodel.EmailHasBeenVerified
	}

	if user.LastSend != nil {
		value := common.CalcTimeDiff(*user.LastSend, time.Now())
		if value.Seconds() < 60 {
			return usermodel.ErrDurationTooShort
		}
	}
	code := common.GenVerifiedCode(6)

	mail := mailer.NewMailSender(common.Host, common.Port)
	content := mailer.Mail{
		Subject:  "Your verification code for website keyboard",
		Body:     fmt.Sprintf("%s %s %s", "Your verification code is", code, ". Your code will be expired in 30 minutes"),
		Receiver: email,
		Username: common.Username,
		Password: common.Password,
	}
	if err := biz.store.Update(ctx, map[string]interface{}{"email": email}, map[string]interface{}{"code": code, "last_send": time.Now()}); err != nil {
		return common.ErrCannotUpdateEntity(usermodel.EntityName, err)
	}
	if err := mail.SendMail(content); err != nil {
		return common.ErrInternal(err)
	}
	return nil
}
