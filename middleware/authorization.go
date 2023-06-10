package middleware

import (
	"context"
	"demo/common"
	component "demo/components"
	jwtprovider "demo/components/tokenprovider/jwt"
	usermodel "demo/modules/user/model"
	"fmt"
	"github.com/gin-gonic/gin"
	"strings"
)

type authStore interface {
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*usermodel.User, error)
}

func ErrWrongAuthHeader(err error) *common.AppError {
	return common.NewCustomError(
		err,
		fmt.Sprintf("wrong authen header"),
		fmt.Sprintf("ErrWrongAuthHeader"),
	)
}

func extractTokenFromHeaderString(s string) (string, error) {
	parts := strings.Split(s, " ")
	//"Authorization" : "Bearer {token}"

	if parts[0] != "Bearer" || len(parts) < 2 || strings.TrimSpace(parts[1]) == "" {
		return "", ErrWrongAuthHeader(nil)
	}

	return parts[1], nil
}

func RequiredAuth(appCtx component.AppContext, authStore authStore) func(c *gin.Context) {
	tokenProvider := jwtprovider.NewTokenProvider(appCtx.SecretKey())

	return func(c *gin.Context) {
		token, err := extractTokenFromHeaderString(c.GetHeader("Authorization"))

		if err != nil {
			panic(err)
		}

		payload, err := tokenProvider.Validate(token)
		if err != nil {
			panic(err)
		}

		id, err := common.FromBase58(payload.UserId)

		user, err := authStore.FindDataWithCondition(c.Request.Context(), map[string]interface{}{"id": id.GetLocalID()}, "Avatar")

		if err != nil {
			panic(err)
		}
		if user.Status != usermodel.StatusVerified {
			panic(usermodel.ErrEmailNotVerified)
		}
		c.Set(common.CurrentUser, user)
		c.Next()
	}
}
