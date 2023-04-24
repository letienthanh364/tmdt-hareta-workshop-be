package itembiz

import (
	"context"
	"demo/common"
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
	if err := s.store.Create(ctx, data); err != nil {
		return common.ErrCannotCreateEntity(itemmodel.EntityName, err)
	}
	return nil
}
