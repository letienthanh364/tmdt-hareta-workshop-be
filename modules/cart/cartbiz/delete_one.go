package cartbiz

import (
	"context"
	"demo/common"
	"demo/modules/cart/cartmodel"
	"errors"
)

type DeleteOneStore interface {
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*cartmodel.CartModel, error)
}

type DeleteOneBiz struct {
	store DeleteOneStore
}

func NewDeleteOneBiz(store DeleteOneStore) *DeleteOneBiz {
	return &DeleteOneBiz{store: store}
}

func (biz *DeleteOneBiz) DeleteOne(ctx context.Context, userID int, itemID string) error {
	uid, err := common.FromBase58(itemID)
	if err != nil {
		return err
	}
	item, err := biz.store.Find(ctx, map[string]interface{}{"user_id": userID, "item_id": uid.GetLocalID(), "status": 1})
	if err != nil {
		if err == common.RecordNotFound {
			return common.ErrEntityNotFound(cartmodel.EntityName, err)
		}
		return common.ErrCannotGetEntity(cartmodel.EntityName, err)
	}

	if item.Quantity > 0 {
		item.Quantity--

		if item.Quantity == 0 {
			item.Status = 0
		}
		if err := biz.store.Update(ctx,
			map[string]interface{}{"user_id": userID, "item_id": uid.GetLocalID(), "status": 1},
			map[string]interface{}{"status": item.Status}); err != nil {
			return common.ErrCannotUpdateEntity(cartmodel.EntityName, err)
		}
	} else {
		return common.ErrEntityDeleted(cartmodel.EntityName, errors.New("This item has been deleted"))
	}

	return nil
}
