package userbiz

import (
	"context"
	"crypto/sha256"
	"demo/common"
	"demo/components/tokenprovider"
	jwtprovider "demo/components/tokenprovider/jwt"
	usermodel "demo/modules/user/model"
	"fmt"
	"github.com/go-redis/redis/v8"
)

type loginStore interface {
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*usermodel.User, error)
}

type loginBiz struct {
	store loginStore
}

func NewLoginBiz(store loginStore) *loginBiz {
	return &loginBiz{store: store}
}
func (biz *loginBiz) Login(ctx context.Context, data *usermodel.UserLogin, secretKey string, rdc *redis.Client) (*tokenprovider.Token, error) {
	item, err := biz.store.FindDataWithCondition(ctx, map[string]interface{}{"email": data.Email})
	if err != nil {
		if err == common.RecordNotFound {
			return nil, common.ErrEntityNotFound(usermodel.EntityName, err)
		}
		return nil, common.ErrCannotGetEntity(usermodel.EntityName, err)
	}

	hash := sha256.New()
	hash.Write([]byte(data.Password + item.Salt))
	if item.Password != fmt.Sprintf("%x", hash.Sum(nil)) {
		return nil, usermodel.ErrUsernameOrPasswordInvalid
	}

	if item.Status != usermodel.StatusVerified {
		return nil, usermodel.ErrEmailNotVerified
	}

	tokenProvider := jwtprovider.NewTokenProvider(secretKey)
	item.Mask(false)
	sessionId := common.GenSalt(20)
	payload := tokenprovider.TokenPayload{
		UserId:    item.FakeId.String(),
		Role:      item.Role,
		SessionID: sessionId,
	}
	_, err = rdc.Set(ctx, fmt.Sprintf("%s_%d_%s", common.UserSessionId, item.Id, sessionId), "1", 0).Result()
	token, err := tokenProvider.Generate(payload, common.ExpiryAccessToken)
	if err != nil {
		return nil, tokenprovider.ErrEncodingToken
	}
	return token, err
}
