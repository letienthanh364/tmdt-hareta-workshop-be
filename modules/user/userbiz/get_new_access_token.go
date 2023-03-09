package userbiz

import (
	"context"
	"demo/common"
	"demo/components/tokenprovider"
)

type GetAccessTokenBiz struct {
	tokenProvider tokenprovider.Provider
}

func NewGetAccessTokenBiz(tokenProvider tokenprovider.Provider) *GetAccessTokenBiz {
	return &GetAccessTokenBiz{tokenProvider: tokenProvider}
}

func (biz *GetAccessTokenBiz) GetNewAccessToken(ctx context.Context, refreshToken string) (*string, error) {
	payload, err := biz.tokenProvider.Validate(refreshToken)
	if err != nil {
		return nil, err
	}
	if !payload.IsRefreshToken {
		return nil, tokenprovider.ErrInvalidToken
	}
	accessToken, err := biz.tokenProvider.Generate(*payload, common.ExpiryAccessToken)
	if err != nil {
		return nil, err
	}
	return &accessToken.Token, nil
}
