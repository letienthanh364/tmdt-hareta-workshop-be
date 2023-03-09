package cartbiz

import (
	"context"
	"demo/common"
	"demo/modules/cart/cartmodel"
)

type ListStore interface {
	List(ctx context.Context, conditions map[string]interface{}, paging *common.Paging, moreInfo ...string) ([]cartmodel.CartModel, error)
}

type ListBiz struct {
	store ListStore
}

func NewListBiz(store ListStore) *ListBiz {
	return &ListBiz{store: store}
}

func (s *ListBiz) List(ctx context.Context, paging *common.Paging, userID int) ([]cartmodel.CartModel, error) {
	data, err := s.store.List(ctx, map[string]interface{}{"user_id": userID, "status": 1}, paging, "Item")
	for i := range data {
		data[i].Item.Mask()
	}
	return data, err
}
