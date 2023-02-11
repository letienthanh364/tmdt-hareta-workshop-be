package userbiz

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
	"time"
)

type VerifyForgotPasswordSlugStore interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
}

type VerifyForgotPasswordSlugBiz struct {
	store VerifyForgotPasswordSlugStore
}

func NewVerifyForgotPasswordSlugBiz(store VerifyForgotPasswordSlugStore) *VerifyForgotPasswordSlugBiz {
	return &VerifyForgotPasswordSlugBiz{store: store}
}

func (biz *VerifyForgotPasswordSlugBiz) VerifyForgotPasswordSlug(ctx context.Context, slug string) error {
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
	return nil
}
