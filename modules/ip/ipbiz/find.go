package ipbiz

import (
	"context"
	"demo/common"
	"demo/modules/ip/ipmodel"
)

type FindStore interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*ipmodel.IP, error)
}

type FindBiz struct {
	store FindStore
}

func NewFindBiz(store FindStore) *FindBiz {
	return &FindBiz{store: store}
}

func (biz *FindBiz) Find(ctx context.Context, ip string) (*ipmodel.IP, error) {
	value, err := biz.store.Find(ctx, map[string]interface{}{"ip": ip})
	if err != nil {
		if err == common.RecordNotFound {
			return nil, common.ErrEntityNotFound(ipmodel.EntityName, err)
		}
		return nil, common.ErrCannotGetEntity(ipmodel.EntityName, err)
	}
	return value, nil
}
