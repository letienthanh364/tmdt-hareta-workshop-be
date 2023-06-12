package itemimagebiz

import (
	"context"
	"demo/common"
	itemimagemodel "demo/modules/item_image/model"
)

type createStore interface {
	Create(ctx context.Context, data *itemimagemodel.ItemImage) error
}

type createBiz struct {
	store createStore
}

func NewCreateBiz(store createStore) *createBiz {
	return &createBiz{
		store: store,
	}
}

func (biz *createBiz) Create(ctx context.Context, data *itemimagemodel.ItemCreate) (*itemimagemodel.ItemImage, error) {
	itemId, err := common.FromBase58(data.ItemId)
	if err != nil {
		return nil, common.ErrInvalidRequest(err)
	}
	imageId, err := common.FromBase58(data.ItemId)
	if err != nil {
		return nil, common.ErrInvalidRequest(err)
	}
	dataCreate := itemimagemodel.ItemImage{
		ItemId:  int64(itemId.GetLocalID()),
		ImageId: int64(imageId.GetLocalID()),
	}
	if err := biz.store.Create(ctx, &dataCreate); err != nil {
		return nil, common.ErrCannotCreateEntity(itemimagemodel.EntityName, err)
	}
	dataCreate.Mask(false)
	return &dataCreate, nil
}
