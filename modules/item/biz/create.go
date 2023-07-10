package itembiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/appCommon"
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
		Name:        data.Name,
		Category:    data.Category,
		Quantity:    data.Quantity,
		Discount:    data.Discount,
		Description: data.Description,
		Collection:  data.Collection,
		Type:        data.Type,
		Price:       data.Price,
		LikeCount:   0,
		ProductLine: data.ProductLine,
	}
	if err := biz.store.Create(ctx, item); err != nil {
		return nil, appCommon.ErrCannotCreateEntity(itemmodel.EntityName, err)
	}
	item.Mask(false)
	return item, nil
}
