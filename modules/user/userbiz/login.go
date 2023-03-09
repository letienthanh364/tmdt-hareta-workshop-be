package userbiz

import (
	"context"
	"demo/common"
	component "demo/components"
	"demo/components/tokenprovider"
	"demo/modules/user/usermodel"
	"demo/redis/appredis"
	"fmt"
	"time"
)

type LoginStorage interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
}

type loginBusiness struct {
	appCtx        component.AppContext
	storeUser     LoginStorage
	tokenProvider tokenprovider.Provider
	hasher        Hasher
	expiry        int
}

func NewLoginBusiness(storeUser LoginStorage, tokenProvider tokenprovider.Provider,
	hasher Hasher, expiry int) *loginBusiness {
	return &loginBusiness{
		storeUser:     storeUser,
		tokenProvider: tokenProvider,
		hasher:        hasher,
		expiry:        expiry,
	}
}

// 1. Find user, email
// 2. Hash pass from input and compare with pass in db
// 3. Provider: issue JWT token for client
// 3.1. Access token and refresh token
// 4. Return token(s)

func (business *loginBusiness) Login(ctx context.Context, data *usermodel.UserLogin, redis *appredis.Redis) (*usermodel.Account, error) {
	user, err := business.storeUser.Find(ctx, map[string]interface{}{"email": data.Email})
	if err != nil {
		if err != common.RecordNotFound {
			return nil, common.ErrEntityNotFound(usermodel.EntityName, err)
		}
	}
	if user == nil {
		user, err = business.storeUser.Find(ctx, map[string]interface{}{"username": data.Email})
		if err != nil {
			if err == common.RecordNotFound {
				return nil, common.ErrEntityNotFound(usermodel.EntityName, err)
			}
			return nil, err
		}
	}

	if user == nil {
		return nil, common.ErrEntityNotFound(usermodel.EntityName, err)
	}
	if user.Verified == false {
		return nil, usermodel.EmailIsNotVerified
	}
	passHashed := business.hasher.Hash(data.Password + user.Salt)

	if user.Password != passHashed {
		return nil, usermodel.ErrUsernameOrPasswordInvalid
	}

	sessionID := common.GenSessionID(30)
	payload_access := tokenprovider.TokenPayload{
		UserId:    user.Id,
		Role:      user.Role,
		SessionID: sessionID,
	}
	payload_refresh := tokenprovider.TokenPayload{
		UserId:         user.Id,
		Role:           user.Role,
		SessionID:      sessionID,
		IsRefreshToken: true,
	}
	if err := redis.Set(ctx, fmt.Sprintf("%s:%d:%s", common.CurrentUser, user.Id, sessionID), 1, time.Hour*24*3); err != nil {
		return nil, common.ErrInternal(err)
	}
	accessToken, err := business.tokenProvider.Generate(payload_access, common.ExpiryAccessToken)
	refreshToken, err := business.tokenProvider.Generate(payload_refresh, common.ExpiryRefreshToken)
	if err != nil {
		return nil, common.ErrInternal(err)
	}

	account := usermodel.NewAccount(accessToken, refreshToken)
	return account, nil
}
