package itemlikebiz

import (
	"context"
	"demo/common"
	"demo/modules/item_like/itemlikemodel"
)

type LikeItemStore interface {
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*itemlikemodel.ItemLikeModel, error)
	Create(ctx context.Context, data *itemlikemodel.ItemLikeModel) error
}

type LikeItemBiz struct {
	store LikeItemStore
}

func NewLikeItemBiz(store LikeItemStore) *LikeItemBiz {
	return &LikeItemBiz{store: store}
}

func (biz *LikeItemBiz) LikeItem(ctx context.Context, userID, itemID int) error {
	item, err := biz.store.Find(ctx, map[string]interface{}{"user_id": userID, "item_id": itemID})
	if err != nil && err != common.RecordNotFound {
		return common.ErrCannotGetEntity(itemlikemodel.EntityName, err)
	}
	if err == common.RecordNotFound {
		if err := biz.store.Create(ctx, &itemlikemodel.ItemLikeModel{
			ItemID: itemID,
			UserID: userID,
		}); err != nil {
			return common.ErrCannotCreateEntity(itemlikemodel.EntityName, err)
		}
		return nil
	}

	if item.Status == true {
		return itemlikemodel.ErrUserLikedItem
	}

	if err := biz.store.Update(ctx,
		map[string]interface{}{"user_id": userID, "item_id": itemID},
		map[string]interface{}{"status": true}); err != nil {
		return common.ErrCannotUpdateEntity(itemlikemodel.EntityName, err)
	}
	return nil
}
