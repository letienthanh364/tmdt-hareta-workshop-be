package userbiz

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
	"time"
)

type ForgotPasswordStore interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}

type ForgotPasswordBiz struct {
	store ForgotPasswordStore
}

func NewForgotPasswordBiz(store ForgotPasswordStore) *ForgotPasswordBiz {
	return &ForgotPasswordBiz{store: store}
}

func (biz *ForgotPasswordBiz) ChangePassword(ctx context.Context, slug, password string) error {
	user, err := biz.store.Find(ctx, map[string]interface{}{"refresh_password_slug": slug})
	if err != nil || user == nil {
		if err == common.RecordNotFound {
			return common.ErrEntityNotFound(usermodel.EntityName, err)
		}
		return err
	}
	if common.CalcTimeDiff(*user.TimeResendPassword, time.Now()) > time.Minute*30 {
		return usermodel.LinkIsExpired
	}
	if err := biz.store.Update(ctx, map[string]interface{}{"id": user.Id}, map[string]interface{}{
		"password":              password,
		"refresh_password_slug": "",
		"time_resend_password":  nil,
	}); err != nil {
		return err
	}
	return nil
}
