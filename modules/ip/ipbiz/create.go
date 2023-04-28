package ipbiz

import (
	"context"
	"demo/common"
	"demo/modules/ip/ipmodel"
	"errors"
)

type CreateStore interface {
	Create(ctx context.Context, ip *ipmodel.IP) error
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*ipmodel.IP, error)
}

type CreateBiz struct {
	store CreateStore
}

func NewCreateBiz(store CreateStore) *CreateBiz {
	return &CreateBiz{store: store}
}

func (biz *CreateBiz) Create(ctx context.Context, ip string) error {
	data, err := biz.store.Find(ctx, map[string]interface{}{"ip": ip})
	if err != nil {
		if err != common.RecordNotFound {
			return common.ErrCannotGetEntity(ipmodel.EntityName, err)
		}
	}
	if data != nil {
		return common.ErrEntityExisted(ipmodel.EntityName, errors.New("Ip exists"))
	}
	data = &ipmodel.IP{
		IP: ip,
	}
	if err := biz.store.Create(ctx, data); err != nil {
		return common.ErrCannotCreateEntity(ipmodel.EntityName, err)
	}
	return nil
}
