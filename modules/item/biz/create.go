package itembiz

import (
	"context"
	"hareta/appCommon"
	itemmodel "hareta/modules/item/model"
)

type createStore interface {
	Create(ctx context.Context, data *itemmodel.Item) error
}
type createBiz struct {
	store createStore
}

func NewCreateBiz(store createStore) *createBiz {
	return &createBiz{store: store}
}

func (biz *createBiz) Create(ctx context.Context, data *itemmodel.ItemCreate) (*itemmodel.Item, error) {
	item := &itemmodel.Item{
		SQLModel: appCommon.SQLModel{},
		ItemAttr: itemmodel.ItemAttr{
			Name:        data.Name,
			ProductLine: data.ProductLine,
			Category:    data.Category,
			Quantity:    data.Quantity,
			Discount:    data.Discount,
			Collection:  data.Collection,
			Type:        data.Type,
			Price:       data.Price,
			Color:       data.Color,
		},
		ItemSystem: itemmodel.ItemSystem{
			Sold:       0,
			LikeCount:  0,
			CronStatus: 0,
			Tag:        0,
		},
		Description: data.Description,
		AvatarId:    0,
		Avatar:      nil,
	}
	if err := biz.store.Create(ctx, item); err != nil {
		return nil, appCommon.ErrCannotCreateEntity(itemmodel.EntityName, err)
	}
	item.Mask(false)
	return item, nil
}
