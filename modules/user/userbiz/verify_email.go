package userbiz

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
	"time"
)

type AuthMailStorage interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}
type AuthMail struct {
	store AuthMailStorage
}

func NewAuthMail(store AuthMailStorage) *AuthMail {
	return &AuthMail{store: store}
}

func (biz *AuthMail) AuthenticateEmail(ctx context.Context, data usermodel.UserVerify) (*usermodel.VerifyResData, error) {
	user, err := biz.store.Find(ctx, map[string]interface{}{"email": data.Email})
	if err != nil || user == nil {
		return nil, common.ErrCannotGetEntity(usermodel.EntityName, err)
	}
	if user.Verified {
		return nil, usermodel.EmailHasBeenVerified
	}
	if user.Code == "" {
		return nil, usermodel.CodeIsNotCorrectOrExpired
	}

	res := usermodel.VerifyResData{
		Attempt: user.Attempt,
		Success: true,
	}

	if user.LastSend != nil {
		val := common.CalcTimeDiff(*user.LastSend, time.Now())
		if val.Minutes() > 30 {
			return nil, usermodel.CodeIsNotCorrectOrExpired
		}
	}
	if user.Code == data.Code {
		if err := biz.store.Update(ctx, map[string]interface{}{"email": data.Email}, map[string]interface{}{
			"verified": 1,
		}); err != nil {
			return nil, common.ErrCannotUpdateEntity(usermodel.EntityName, err)
		}
	} else {
		if user.Attempt == 4 {
			if err := biz.store.Update(ctx, map[string]interface{}{"email": data.Email}, map[string]interface{}{
				"verified": 0,
				"code":     "",
				"attempt":  0,
			}); err != nil {
				return nil, common.ErrCannotUpdateEntity(usermodel.EntityName, err)
			}
			res.Success = false
			res.Attempt++
		} else {
			if err := biz.store.Update(ctx, map[string]interface{}{"email": data.Email}, map[string]interface{}{
				"verified": 0,
				"attempt":  user.Attempt + 1,
			}); err != nil {
				return nil, common.ErrCannotUpdateEntity(usermodel.EntityName, err)
			}
			res.Attempt++
		}
	}
	return &res, nil
}
