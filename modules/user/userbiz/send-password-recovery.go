package userbiz

import (
	"context"
	"demo/common"
	"demo/mailer"
	"demo/modules/user/usermodel"
	"fmt"
	"time"
)

type SendPasswordStore interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}

type SendPasswordBiz struct {
	store SendPasswordStore
}

func NewSendPasswordBiz(store SendPasswordStore) *SendPasswordBiz {
	return &SendPasswordBiz{store: store}
}

func (biz *SendPasswordBiz) SendRefreshPasswordLink(ctx context.Context, username string, mail *mailer.MailSender) error {
	user, err := biz.store.Find(ctx, map[string]interface{}{"username": username})
	if err != nil && err != common.RecordNotFound {
		return err
	}
	if user == nil {
		user, err = biz.store.Find(ctx, map[string]interface{}{"username": username})
		if err != nil || user == nil {
			if err == common.RecordNotFound {
				return common.ErrEntityNotFound(usermodel.EntityName, err)
			}
			return err
		}
	}
	if user.TimeResendPassword != nil && common.CalcTimeDiff(*user.TimeResendPassword, time.Now()) < time.Minute {
		return usermodel.ErrDurationTooShort
	}
	slug := common.GenSalt(30)
	if err := biz.store.Update(ctx, map[string]interface{}{"id": user.Id}, map[string]interface{}{
		"refresh_password_slug": slug,
		"time_resend_password":  time.Now(),
	}); err != nil {
		return err
	}

	content := mailer.Mail{
		Subject:  "Your link to refresh your password",
		Body:     fmt.Sprintf("<html><body><h3>Hello, click this link to verify your account <a href=\"http://localhost:8080/passwordRecovery/%s\">link<a></h3></body></html>", slug),
		Receiver: user.Email,
		Username: common.Username,
		Password: common.Password,
	}
	if err := mail.SendMail(content); err != nil {
		return err
	}
	return nil
}
