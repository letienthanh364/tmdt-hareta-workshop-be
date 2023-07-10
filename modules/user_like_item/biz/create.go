package userlikeitembiz

import (
	"context"
	"errors"
	"hareta/common"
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
	itemId, err := common.FromBase58(data.ItemId)
	if err != nil {
		return common.ErrInvalidRequest(err)
	}
	res, err := biz.store.FindDataWithCondition(ctx, map[string]interface{}{
		"user_id": user.Id,
		"item_id": itemId.GetLocalID(),
	})

	if err != nil {
		if err != common.RecordNotFound {
			return common.ErrCannotGetEntity(userlikeitemmodel.EntityName, err)
		}
	}

	if res != nil {
		return common.ErrEntityExisted(userlikeitemmodel.EntityName, errors.New("user has liked this item"))
	}

	item, err := biz.itemStore.FindDataWithCondition(ctx, map[string]interface{}{
		"id": itemId.GetLocalID(),
	})

	if item.Status == itemmodel.StatusDeleted {
		return common.ErrEntityDeleted(itemmodel.EntityName, errors.New("item has been deleted"))
	}
	if err != nil {
		if err == common.RecordNotFound {
			return common.ErrEntityNotFound(itemmodel.EntityName, err)
		}
		return common.ErrCannotGetEntity(itemmodel.EntityName, err)
	}

	if err := biz.store.Create(ctx, &userlikeitemmodel.UserLikeItem{
		UserId: user.Id,
		ItemId: int64(itemId.GetLocalID()),
	}); err != nil {
		return common.ErrCannotCreateEntity(userlikeitemmodel.EntityName, err)
	}
	if err = biz.itemStore.UpdateWithCondition(ctx, map[string]interface{}{
		"id": item.Id,
	}, map[string]interface{}{
		"quantity": item.Quantity + 1,
	}); err != nil {
		return common.ErrCannotUpdateEntity(itemmodel.EntityName, err)
	}
	return nil
}
