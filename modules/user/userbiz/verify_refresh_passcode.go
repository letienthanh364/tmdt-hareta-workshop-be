package userbiz

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
	"time"
)

type VerifyRequestPasscodeStorage interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}

type VerifyRequestPasscodeBiz struct {
	store VerifyRequestPasscodeStorage
}

func NewVerifyRequestPasscodeBiz(store VerifyRequestPasscodeStorage) *VerifyRequestPasscodeBiz {
	return &VerifyRequestPasscodeBiz{
		store: store,
	}
}

func (biz *VerifyRequestPasscodeBiz) VerifyRequestPasscode(ctx context.Context, email string, code string) (*usermodel.VerifyResData, error) {
	user, err := biz.store.Find(ctx, map[string]interface{}{"email": email})
	if user == nil || err != nil {
		return nil, common.ErrEntityNotFound(usermodel.EntityName, err)
	}
	if user.LastRequired != nil {
		value := common.CalcTimeDiff(*user.LastRequired, time.Now())
		if value.Minutes() > 30 {
			return nil, usermodel.CodeIsNotCorrectOrExpired
		}
	}
	if user.CodeRefreshPass == "" {
		return nil, usermodel.CodeIsNotCorrectOrExpired
	}
	if user.AttemptRefresh == 5 {
		return nil, usermodel.NumberOfTriesExceed
	}
	res := usermodel.VerifyResData{
		Attempt: user.Attempt,
		Success: false,
	}
	data := make(map[string]interface{})
	if user.CodeRefreshPass == code {
		data["code_refresh_pass"] = ""
		data["attempt_refresh"] = 0
		res.Success = true
	} else {
		data["attempt_refresh"] = user.AttemptRefresh + 1
		res.Attempt++
	}
	if err := biz.store.Update(ctx, map[string]interface{}{"email": email}, data); err != nil {
		return nil, common.ErrCannotUpdateEntity(usermodel.EntityName, err)
	}
	return &res, nil
}
