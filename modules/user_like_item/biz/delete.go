package userlikeitembiz

import (
	"context"
	"demo/common"
	usermodel "demo/modules/user/model"
	userlikeitemmodel "demo/modules/user_like_item/model"
)

type deleteStore interface {
	DeleteWithCondition(ctx context.Context, conditions map[string]interface{}) error
}

type deleteBiz struct {
	store deleteStore
}

func NewDeleteBiz(store deleteStore) *deleteBiz {
	return &deleteBiz{store: store}
}

func (biz *deleteBiz) Delete(ctx context.Context, user *usermodel.User, data *userlikeitemmodel.UserLikeItemDelete) error {
	id, err := common.FromBase58(data.ItemId)
	if err != nil {
		return common.ErrInvalidRequest(err)
	}
	if err := biz.store.DeleteWithCondition(ctx, map[string]interface{}{
		"user_id": user.Id,
		"item_id": id.GetLocalID(),
	}); err != nil {
		return common.ErrCannotDeleteEntity(userlikeitemmodel.EntityName, err)
	}
	return nil
}
