package itemimagebiz

import (
	"context"
	"hareta/common"
	imagemodel "hareta/modules/image/model"
	itemimagemodel "hareta/modules/item_image/model"
)

type createStore interface {
	Create(ctx context.Context, data *itemimagemodel.ItemImage) error
}
type imageCreateStore interface {
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*imagemodel.Image, error)
}
type createBiz struct {
	store            createStore
	imageCreateStore imageCreateStore
}

func NewCreateBiz(store createStore, imageCreateStore imageCreateStore) *createBiz {
	return &createBiz{
		store:            store,
		imageCreateStore: imageCreateStore,
	}
}

func (biz *createBiz) Create(ctx context.Context, data *itemimagemodel.ItemCreate) (*itemimagemodel.ItemImage, error) {
	itemId, err := common.FromBase58(data.ItemId)
	if err != nil {
		return nil, common.ErrInvalidRequest(err)
	}
	imageId, err := common.FromBase58(data.ImageId)
	if err != nil {
		return nil, common.ErrInvalidRequest(err)
	}

	_, err = biz.imageCreateStore.FindDataWithCondition(ctx, map[string]interface{}{"id": imageId.GetLocalID()})
	if err != nil {
		if err == common.RecordNotFound {
			return nil, common.ErrEntityNotFound(imagemodel.EntityName, err)
		}
		return nil, common.ErrCannotGetEntity(imagemodel.EntityName, err)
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
