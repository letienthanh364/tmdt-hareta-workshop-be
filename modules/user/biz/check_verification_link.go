package userbiz

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"hareta/common"
	usermodel "hareta/modules/user/model"
	"strconv"
)

type checkVerificationStore interface {
	UpdateWithCondition(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}
type checkLinkBiz struct {
	store checkVerificationStore
}

func NewCheckLinkBiz(store checkVerificationStore) *checkLinkBiz {
	return &checkLinkBiz{store: store}
}

func (biz *checkLinkBiz) CheckLink(ctx context.Context, rdc *redis.Client, link string) error {
	s, err := rdc.Get(ctx, fmt.Sprintf("%s_%s", common.UserVerification, link)).Result()
	if err != nil {
		if err == redis.Nil {
			return usermodel.ErrLinkIsInvalid
		}
		return common.ErrInternal(err)
	}
	userId, err := strconv.Atoi(s)
	if err != nil {
		return common.ErrInternal(err)
	}
	if err := biz.store.UpdateWithCondition(ctx, map[string]interface{}{"id": userId}, map[string]interface{}{"status": usermodel.StatusVerified}); err != nil {
		return common.ErrCannotUpdateEntity(usermodel.EntityName, err)
	}
	rdc.Del(ctx, fmt.Sprintf("%s_%s", common.UserVerification, link))
	rdc.Del(ctx, fmt.Sprintf("%s_%d", common.UserVerificationTime, userId))

	return nil
}
