package itembiz

import (
	"context"
	"demo/modules/item/itemmodel"
)

type CreateStore interface {
	Create(ctx context.Context, data *itemmodel.ItemModel) error
}

type CreateBiz struct {
	store CreateStore
}

func NewCreateBiz(store CreateStore) *CreateBiz {
	return &CreateBiz{store: store}
}

func (s *CreateBiz) Create(ctx context.Context, data *itemmodel.ItemModel) error {
	return s.store.Create(ctx, data)
}
