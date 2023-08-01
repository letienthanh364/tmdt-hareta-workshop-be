package itembiz

import (
	"context"
	"hareta/common"
	itemmodel "hareta/modules/item/model"
)

type findStore interface {
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*itemmodel.Item, error)
}

type findBiz struct {
	store findStore
}

func NewFindBiz(store findStore) *findBiz {
	return &findBiz{store: store}
}

func (biz *findBiz) Find(ctx context.Context, filter *itemmodel.ItemFind) (*itemmodel.Item, error) {
	id, err := common.FromBase58(filter.Id)
	if err != nil {
		return nil, common.ErrInvalidRequest(err)
	}
	item, err := biz.store.FindDataWithCondition(ctx, map[string]interface{}{
		"id": id.GetLocalID(),
	}, "Avatar")
	if err != nil {
		if err == common.RecordNotFound {
			return nil, common.ErrEntityNotFound(itemmodel.EntityName, err)
		}
		return nil, common.ErrCannotGetEntity(itemmodel.EntityName, err)
	}
	item.Mask(false)
	if item.Avatar != nil {
		item.Avatar.Mask(false)
	}
	item.HideSensitiveData()
	return item, nil
}
