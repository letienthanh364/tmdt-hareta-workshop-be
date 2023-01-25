package userbiz

import (
	"context"
	"demo/common"
	"demo/mailer"
	"demo/modules/user/usermodel"
	"fmt"
	"time"
)

type SendPasswordCodeStore interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}

type SendPasswordCodeBiz struct {
	store SendPasswordCodeStore
}

func NewSendPasswordCode(store SendPasswordCodeStore) *SendPasswordCodeBiz {
	return &SendPasswordCodeBiz{
		store: store,
	}
}

func (biz *SendPasswordCodeBiz) SendPasswordCode(ctx context.Context, email string) error {
	user, err := biz.store.Find(ctx, map[string]interface{}{
		"email": email,
	})
	if err != nil || user == nil {
		return common.ErrEntityNotFound(usermodel.EntityName, err)
	}

	if user.LastRequired != nil {
		value := common.CalcTimeDiff(*user.LastRequired, time.Now())
		if value.Seconds() < 60 {
			return usermodel.ErrDurationTooShort
		}
	}
	code := common.GenVerifiedCode(6)
	mail := mailer.NewMailSender(common.Host, common.Port)
	content := mailer.Mail{
		Subject:  "Your code for website keyboard to refresh your password",
		Body:     fmt.Sprintf("%s %s %s", "Your code is", code, ". Your code will be expired in 30 minutes"),
		Receiver: email,
		Username: common.Username,
		Password: common.Password,
	}

	if err := biz.store.Update(ctx, map[string]interface{}{
		"email": email,
	}, map[string]interface{}{
		"code_refresh_pass": code,
		"last_required":     time.Now(),
		"attempt_refresh":   0,
	}); err != nil {
		return common.ErrCannotUpdateEntity(usermodel.EntityName, err)
	}

	if err := mail.SendMail(content); err != nil {
		return common.ErrInternal(err)
	}

	return nil
}
