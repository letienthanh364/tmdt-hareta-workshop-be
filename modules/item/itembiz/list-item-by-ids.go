package itembiz

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
)

type ListByIdsStore interface {
	ListItemByIds(ctx context.Context, id []uint32) ([]itemmodel.ItemModel, error)
}

type ListByIdsBiz struct {
	store ListByIdsStore
}

func NewListByIdsBiz(store ListByIdsStore) *ListByIdsBiz {
	return &ListByIdsBiz{store: store}
}

func (biz *ListByIdsBiz) ListItemByIds(ctx context.Context, id []string) ([]itemmodel.ItemModel, error) {
	ids := make([]uint32, len(id))
	for i := range id {
		uid, err := common.FromBase58(id[i])
		if err != nil {
			return nil, common.ErrCannotListEntity(itemmodel.EntityName, err)
		}
		ids[i] = uid.GetLocalID()
	}
	items, err := biz.store.ListItemByIds(ctx, ids)
	if err != nil {
		return nil, common.ErrCannotListEntity(itemmodel.EntityName, err)
	}

	for i := range items {
		items[i].Mask()
	}
	return items, nil
}
