package itembiz

import (
	"context"
	"hareta/common"
	imagemodel "hareta/modules/image/model"
	itemmodel "hareta/modules/item/model"
)

type createStore interface {
	Create(ctx context.Context, data *itemmodel.Item) error
}
type imageStore interface {
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*imagemodel.Image, error)
}
type createBiz struct {
	store    createStore
	imgStore imageStore
}

func NewCreateBiz(store createStore, imgStore imageStore) *createBiz {
	return &createBiz{store: store, imgStore: imgStore}
}

func (biz *createBiz) Create(ctx context.Context, data *itemmodel.ItemCreate) (*itemmodel.Item, error) {
	avatarId, err := common.FromBase58(data.AvatarId)
	if err != nil {
		return nil, common.ErrInvalidRequest(err)
	}

	_, err = biz.imgStore.FindDataWithCondition(ctx, map[string]interface{}{"id": avatarId.GetLocalID()})
	if err != nil {
		if err == common.RecordNotFound {
			return nil, common.ErrEntityNotFound(imagemodel.EntityName, err)
		}
		return nil, common.ErrCannotGetEntity(imagemodel.EntityName, err)
	}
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
		AvatarId:    int64(avatarId.GetLocalID()),
	}
	if err := biz.store.Create(ctx, &createData); err != nil {
		return nil, common.ErrCannotCreateEntity(itemmodel.EntityName, err)
	}
	createData.Mask(false)
	return &createData, nil
}
