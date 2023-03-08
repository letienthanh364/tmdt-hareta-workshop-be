package cartbiz

import (
	"context"
	"demo/modules/cart/cartmodel"
)

type CreateStore interface {
	Create(ctx context.Context, data *cartmodel.CartModel) error
}

type CreateBiz struct {
	store CreateStore
}

func NewCreateBiz(store CreateStore) *CreateBiz {
	return &CreateBiz{store: store}
}

func (s *CreateBiz) Create(ctx context.Context, data *cartmodel.CartModel) error {
	return s.store.Create(ctx, data)
}
