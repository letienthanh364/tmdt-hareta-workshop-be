package userlikeitembiz

import (
	"context"
	"errors"
	"hareta/appCommon"
	itemmodel "hareta/modules/item/model"
	usermodel "hareta/modules/user/model"
	userlikeitemmodel "hareta/modules/user_like_item/model"
)

type likeStore interface {
	Create(ctx context.Context, data *userlikeitemmodel.UserLikeItem) error
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*userlikeitemmodel.UserLikeItem, error)
}
type itemLikeStore interface {
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*itemmodel.Item, error)
	UpdateWithCondition(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}
type likeBiz struct {
	store     likeStore
	itemStore itemLikeStore
}

func NewLikeBiz(store likeStore, store2 itemLikeStore) *likeBiz {
	return &likeBiz{store: store, itemStore: store2}
}

func (biz *likeBiz) Like(ctx context.Context, user *usermodel.User, data *userlikeitemmodel.UserLikeItemCreate) error {
	itemId, err := appCommon.FromBase58(data.ItemId)
	if err != nil {
		return appCommon.ErrInvalidRequest(err)
	}
	res, err := biz.store.FindDataWithCondition(ctx, map[string]interface{}{
		"user_id": user.Id,
		"item_id": itemId.GetLocalID(),
	})

	if err != nil {
		if err != appCommon.RecordNotFound {
			return appCommon.ErrCannotGetEntity(userlikeitemmodel.EntityName, err)
		}
	}

	if res != nil {
		return appCommon.ErrEntityExisted(userlikeitemmodel.EntityName, errors.New("user has liked this item"))
	}

	item, err := biz.itemStore.FindDataWithCondition(ctx, map[string]interface{}{
		"id": itemId.GetLocalID(),
	})

	if item.Status == itemmodel.StatusDeleted {
		return appCommon.ErrEntityDeleted(itemmodel.EntityName, errors.New("item has been deleted"))
	}
	if err != nil {
		if err == appCommon.RecordNotFound {
			return appCommon.ErrEntityNotFound(itemmodel.EntityName, err)
		}
		return appCommon.ErrCannotGetEntity(itemmodel.EntityName, err)
	}

	if err := biz.store.Create(ctx, &userlikeitemmodel.UserLikeItem{
		UserId: user.Id,
		ItemId: int64(itemId.GetLocalID()),
	}); err != nil {
		return appCommon.ErrCannotCreateEntity(userlikeitemmodel.EntityName, err)
	}
	if err = biz.itemStore.UpdateWithCondition(ctx, map[string]interface{}{
		"id": item.Id,
	}, map[string]interface{}{
		"quantity": item.Quantity + 1,
	}); err != nil {
		return appCommon.ErrCannotUpdateEntity(itemmodel.EntityName, err)
	}
	return nil
}
