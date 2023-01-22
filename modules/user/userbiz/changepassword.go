package userbiz

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
	"demo/redis/appredis"
	"fmt"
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

func (s *ChangePasswordBiz) ChangePassword(ctx context.Context, data *usermodel.UserChangePassword, redis *appredis.Redis) error {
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

	if err := redis.DeleteAllSessionID(ctx, fmt.Sprintf("%s:%d:%s", common.CurrentUser, user.Id, "*")); err != nil {
		return common.ErrInternal(err)
	}
	if user.Password != s.hash.Hash(data.Password+user.Salt) {
		return usermodel.ErrUsernameOrPasswordInvalid
	}
	newPassword := s.hash.Hash(data.NewPassword + user.Salt)
	if err := s.store.Update(ctx, map[string]interface{}{"email": data.Email}, map[string]interface{}{"password": newPassword}); err != nil {
		return common.ErrCannotUpdateEntity(usermodel.EntityName, err)
	}
	return nil
}
