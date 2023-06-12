package itembiz

import (
	"context"
	"demo/common"
	itemmodel "demo/modules/item/model"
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
	createData := itemmodel.Item{
		Name:        data.Name,
		Category:    data.Category,
		Quantity:    data.Quantity,
		Description: data.Description,
		Collection:  data.Collection,
		Type:        data.Type,
		Price:       data.Price,
		LikeCount:   0,
		ProductLine: data.ProductLine,
	}
	if err := biz.store.Create(ctx, &createData); err != nil {
		return nil, common.ErrCannotCreateEntity(itemmodel.EntityName, err)
	}
	createData.Mask(false)
	return &createData, nil
}
