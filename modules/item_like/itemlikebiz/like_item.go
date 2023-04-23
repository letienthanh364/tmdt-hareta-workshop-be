package itemlikebiz

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
	"demo/modules/item_like/itemlikemodel"
)

type LikeItemStore interface {
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*itemmodel.ItemModel, error)
}

type LikeItemBiz struct {
	store LikeItemStore
}

func NewLikeItemBiz(store LikeItemStore) *LikeItemBiz {
	return &LikeItemBiz{store: store}
}

func (biz *LikeItemBiz) LikeItem(ctx context.Context, userID, itemID int) error {
	item, err := biz.store.Find(ctx, map[string]interface{}{"userID": userID, "itemID": itemID})
	if err != nil && err != common.RecordNotFound {
		return common.ErrCannotGetEntity(itemlikemodel.EntityName, err)
	}

}
