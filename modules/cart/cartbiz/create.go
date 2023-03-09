package cartbiz

import (
	"context"
	"demo/common"
	"demo/modules/cart/cartmodel"
)

type CreateStore interface {
	Create(ctx context.Context, data *cartmodel.CartModel) error
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*cartmodel.CartModel, error)
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}

type CreateBiz struct {
	store CreateStore
}

func NewCreateBiz(store CreateStore) *CreateBiz {
	return &CreateBiz{store: store}
}

func (s *CreateBiz) Create(ctx context.Context, data *cartmodel.CartModel) error {
	item, err := s.store.Find(ctx, map[string]interface{}{"user_id": data.UserID, "item_id": data.ItemID})
	if err != nil {
		if err != common.RecordNotFound {
			return err
		}
	}

	if item != nil {
		item.Quantity++
		if err := s.store.Update(ctx, map[string]interface{}{"user_id": data.UserID, "item_id": data.ItemID},
			map[string]interface{}{"status": 1, "quantity": item.Quantity}); err != nil {
			return err
		}
	} else {
		item = data
		if err := s.store.Create(ctx, item); err != nil {
			return err
		}
	}

	return nil
}
