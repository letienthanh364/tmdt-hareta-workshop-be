package userbiz

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
	"github.com/go-redis/redis/v8"
	"time"
)

type GetProfileStore interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
}

type GetProfileBiz struct {
	store GetProfileStore
}

func NewGetProfileBiz(store GetProfileStore) *GetProfileBiz {
	return &GetProfileBiz{store: store}
}

func (biz *GetProfileBiz) GetProfile(ctx context.Context, userID string, rdc *redis.Client) (*usermodel.UserModel, error) {
	uid, err := common.FromBase58(userID)
	if err != nil {
		return nil, err
	}
	key := "USER_PROFILE_" + userID
	data, err := rdc.Get(ctx, key).Result()

	if err != redis.Nil {
		var user usermodel.UserModel
		if err := common.StringToJson(data, &user); err == nil {
			return &user, nil
		}
	}

	user, err := biz.store.Find(ctx, map[string]interface{}{"id": uid.GetLocalID()})
	if err != nil {
		if err == common.RecordNotFound {
			return nil, common.ErrEntityNotFound(usermodel.EntityName, err)
		}
		return nil, common.ErrCannotGetEntity(usermodel.EntityName, err)
	}

	err = rdc.Watch(ctx, func(tx *redis.Tx) error {
		data, err := common.JsonToString(*user)
		if err != nil {
			return common.ErrInternal(err)
		}
		if _, err := tx.SetNX(ctx, key, data, time.Hour).Result(); err != nil {
			return err
		}
		return nil
	}, key)

	if err != nil {
		return nil, common.ErrInternal(err)
	}

	return user, nil
}
