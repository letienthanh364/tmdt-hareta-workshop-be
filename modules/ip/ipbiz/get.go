package ipbiz

import (
	"context"
	"demo/modules/ip/ipmodel"
)

type GetStore interface {
	Get(ctx context.Context, conditions map[string]interface{}) (*ipmodel.IpModel, error)
}

type GetBiz struct {
	store GetStore
}

func NewGetBiz(store GetStore) *GetBiz {
	return &GetBiz{
		store: store,
	}
}

func (biz *GetBiz) Get(ctx context.Context, ip string) (*ipmodel.IpModel, error) {
	return biz.store.Get(ctx, map[string]interface{}{"ip": ip})
}
