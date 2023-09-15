package itembiz

import (
	"context"
	"hareta/appCommon"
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
	id, err := appCommon.FromBase58(filter.Id)
	if err != nil {
		return nil, appCommon.ErrInvalidRequest(err)
	}
	item, err := biz.store.FindDataWithCondition(ctx, map[string]interface{}{
		"id": id.GetLocalID(),
	}, "Avatar", "Group")
	if err != nil {
		if err == appCommon.RecordNotFound {
			return nil, appCommon.ErrEntityNotFound(itemmodel.EntityName, err)
		}
		return nil, appCommon.ErrCannotGetEntity(itemmodel.EntityName, err)
	}
	item.Mask(false)
	if item.Avatar != nil {
		item.Avatar.Mask(false)
	}
	item.Group.Mask(false)
	item.HideSensitiveData()
	return item, nil
}
