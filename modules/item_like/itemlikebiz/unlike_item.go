package itemlikebiz

import (
	"context"
	"demo/common"
	"demo/modules/item_like/itemlikemodel"
)

type UnLikeItemStore interface {
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*itemlikemodel.ItemLikeModel, error)
}

type UnLikeItemBiz struct {
	store UnLikeItemStore
}

func NewUnlikeItemBiz(store UnLikeItemStore) *UnLikeItemBiz {
	return &UnLikeItemBiz{store: store}
}

func (biz *UnLikeItemBiz) UnLikeItem(ctx context.Context, userID, itemID int) error {
	item, err := biz.store.Find(ctx, map[string]interface{}{"user_id": userID, "item_id": itemID})
	if err != nil {
		if err == common.RecordNotFound {
			return common.ErrEntityNotFound(itemlikemodel.EntityName, err)
		}
		return common.ErrCannotGetEntity(itemlikemodel.EntityName, err)
	}
	if item.Status == false {
		return itemlikemodel.ErrUserDidNotLikeThisItem
	}
	if err := biz.store.Update(ctx, map[string]interface{}{"user_id": userID, "item_id": itemID},
		map[string]interface{}{"status": false}); err != nil {
		return common.ErrCannotUpdateEntity(itemlikemodel.EntityName, err)
	}
	return nil
}
