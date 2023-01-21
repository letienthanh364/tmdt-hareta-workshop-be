package userbiz

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
)

type ChangePasswordStore interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}
type ChangePasswordHash interface {
	Hash(data string) string
}

type ChangePasswordBiz struct {
	store ChangePasswordStore
	hash  ChangePasswordHash
}

func NewChangePasswordBiz(store ChangePasswordStore, hash ChangePasswordHash) *ChangePasswordBiz {
	return &ChangePasswordBiz{store: store, hash: hash}
}

func (s *ChangePasswordBiz) ChangePassword(ctx context.Context, data *usermodel.UserChangePassword) error {
	user, err := s.store.Find(ctx, map[string]interface{}{
		"email": data.Email,
	})
	if err != nil {
		if err == common.RecordNotFound {
			return err
		}
		return common.ErrCannotGetEntity(usermodel.EntityName, err)
	}
	if user == nil {
		return common.ErrEntityNotFound(usermodel.EntityName, nil)
	}

	if user.Password != s.hash.Hash(data.OldPassword+user.Salt) {
		return usermodel.ErrIncorrectOldPassword
	}
	newPassword := s.hash.Hash(data.Password + user.Salt)
	if err := s.store.Update(ctx, map[string]interface{}{"email": data.Email}, map[string]interface{}{"password": newPassword}); err != nil {
		return common.ErrCannotUpdateEntity(usermodel.EntityName, err)
	}
	return nil
}
