package userbiz

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
)

type VerifyAccountStore interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}

type VerifyAccountBiz struct {
	store VerifyAccountStore
}

func NewVerifyAccountBiz(store VerifyAccountStore) *VerifyAccountBiz {
	return &VerifyAccountBiz{
		store: store,
	}
}
func (biz *VerifyAccountBiz) VerifyAccount(ctx context.Context, slug string) error {
	user, err := biz.store.Find(ctx, map[string]interface{}{"verify_slug": slug})
	if err != nil || user == nil {
		if err == common.RecordNotFound {
			return common.ErrEntityNotFound(usermodel.EntityName, err)
		}
		return err
	}
	if user.Verified {
		return usermodel.EmailHasBeenVerified
	}
	if err := biz.store.Update(ctx, map[string]interface{}{"id": user.Id}, map[string]interface{}{"verify_slug": "", "verified": 1}); err != nil {
		return common.ErrCannotUpdateEntity(usermodel.EntityName, err)
	}
	return nil
}
