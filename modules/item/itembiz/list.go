package itembiz

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
)

type ListStore interface {
	List(ctx context.Context, conditions map[string]interface{}, paging *common.Paging) ([]itemmodel.ItemModel, error)
}

type ListBiz struct {
	store ListStore
}

func NewLIstBiz(store ListStore) *ListBiz {
	return &ListBiz{store: store}
}

func (s *ListBiz) ListItem(ctx context.Context, paging *common.Paging) ([]itemmodel.ItemModel, error) {
	items, err := s.store.List(ctx, nil, paging)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Mask()
	}
	return items, err
}
