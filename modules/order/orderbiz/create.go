package orderbiz

import (
	"context"
	"demo/common"
	"demo/modules/order/ordermodel"
)

type CreateStore interface {
	Create(ctx context.Context, data *ordermodel.OrderModel) error
}

type CreateBiz struct {
	store CreateStore
}

func NewCreateBiz(store CreateStore) *CreateBiz {
	return &CreateBiz{
		store: store,
	}
}

func (biz *CreateBiz) Create(ctx context.Context, data *ordermodel.OrderModel) error {
	if err := biz.store.Create(ctx, data); err != nil {
		return common.ErrCannotCreateEntity(ordermodel.EntityName, err)
	}
	return nil
}
