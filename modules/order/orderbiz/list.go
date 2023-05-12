package orderbiz

import (
	"context"
	"demo/common"
	"demo/modules/order/ordermodel"
)

type ListStore interface {
	List(ctx context.Context, conditions map[string]interface{}, paging *common.Paging) ([]ordermodel.OrderModel, error)
}

type ListBiz struct {
	store ListStore
}

func NewListBiz(store ListStore) *ListBiz {
	return &ListBiz{store: store}
}

func (s *ListBiz) ListItem(ctx context.Context, paging *common.Paging, conditions map[string]interface{}) ([]ordermodel.OrderModel, error) {
	items, err := s.store.List(ctx, conditions, paging)
	if err != nil {
		return nil, common.ErrCannotListEntity(ordermodel.EntityName, err)
	}
	for i := range items {
		items[i].Mask()
	}
	return items, err
}
