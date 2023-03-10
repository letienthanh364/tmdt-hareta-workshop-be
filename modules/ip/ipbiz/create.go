package ipbiz

import (
	"context"
	"demo/modules/ip/ipmodel"
)

type CreateStore interface {
	Create(ctx context.Context, data *ipmodel.IpModel) error
}

type CreateBiz struct {
	store CreateStore
}

func NewCreateBiz(store CreateStore) *CreateBiz {
	return &CreateBiz{store: store}
}

func (s *CreateBiz) Create(ctx context.Context, data *ipmodel.IpModel) error {
	return s.store.Create(ctx, data)
}
