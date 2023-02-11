package userbiz

import (
	"context"
	"demo/common"
	"demo/mailer"
	"demo/modules/user/usermodel"
	"fmt"
	"time"
)

type SendLinkVerifyAccountStore interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}

type SendLinkVerifyBiz struct {
	store SendLinkVerifyAccountStore
}

func NewSendLinkVerifyBiz(store SendLinkVerifyAccountStore) *SendLinkVerifyBiz {
	return &SendLinkVerifyBiz{store: store}
}

func (biz *SendLinkVerifyBiz) SendLinkVerify(ctx context.Context, username string, mail *mailer.MailSender) error {
	user, err := biz.store.Find(ctx, map[string]interface{}{"username": username})
	if err != nil || user == nil {
		if err == common.RecordNotFound {
			return common.ErrEntityNotFound(usermodel.EntityName, err)
		}
		return err
	}
	if user.Verified {
		return usermodel.EmailHasBeenVerified
	}

	if user.TimeResend != nil {
		if common.CalcTimeDiff(*user.TimeResend, time.Now()) > time.Hour {
			return usermodel.ErrDurationTooShort
		}
	}

	slug := common.GenSalt(30)
	if err := biz.store.Update(ctx, map[string]interface{}{"id": user.Id},
		map[string]interface{}{"time_resend": time.Now(), "verify_slug": slug}); err != nil {
		return common.ErrCannotUpdateEntity(usermodel.EntityName, err)
	}
	fmt.Println(fmt.Sprintf("<html><body><h3>Hello, click this link to verify your account <a href=\"http://localhost:8080/verifyAccount/%s\">link<a></h3></body></html>", slug))
	content := mailer.Mail{
		Subject:  "Verify your account",
		Body:     fmt.Sprintf("<html><body><h3>Hello, click this link to verify your account <a href=\"http://localhost:8080/verifyAccount/%s\">link<a></h3></body></html>", slug),
		Receiver: user.Email,
		Username: common.Username,
		Password: common.Password,
	}
	if err := mail.SendMail(content); err != nil {
		return err
	}
	return nil
}
