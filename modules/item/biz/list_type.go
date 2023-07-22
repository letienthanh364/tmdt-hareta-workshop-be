package itembiz

import (
	"context"
	"errors"
	"hareta/common"
	itemmodel "hareta/modules/item/model"
)

type listTypeStore interface {
	ListType(ctx context.Context, Type string) ([]string, error)
}

type listTypeBiz struct {
	store listTypeStore
}

func NewListTypeBiz(store listTypeStore) *listTypeBiz {
	return &listTypeBiz{store: store}
}

func (biz *listTypeBiz) List(ctx context.Context, Type string) ([]string, error) {
	for i := range itemmodel.Type {
		if itemmodel.Type[i] == Type {
			res, err := biz.store.ListType(ctx, Type)
			if err != nil {
				return nil, common.ErrCannotListEntity(itemmodel.ItemTypeName, err)
			}
			return res, nil
		}
	}
	return nil, common.ErrInvalidRequest(errors.New("the type does not exist"))
}
