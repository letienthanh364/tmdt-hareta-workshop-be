package itembiz

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
)

type ImageUploadStore interface {
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*itemmodel.ItemModel, error)
}

type ImageUploadBiz struct {
	store ImageUploadStore
}

func NewImageUploadBiz(store ImageUploadStore) *ImageUploadBiz {
	return &ImageUploadBiz{store: store}
}

func (biz *ImageUploadBiz) Upload(ctx context.Context, id int, image *common.Image) error {
	item, err := biz.store.Find(ctx, map[string]interface{}{"id": id})
	if err != nil {
		if err == common.RecordNotFound {
			return common.ErrEntityNotFound(itemmodel.EntityName, err)
		}
		return common.ErrCannotGetEntity(itemmodel.EntityName, err)
	}
	images := make(common.Images, 0)

	if item.Images != nil {
		images = *item.Images
	}
	images = append(images, *image)
	item.Images = &images
	if err := biz.store.Update(ctx, map[string]interface{}{"id": id}, map[string]interface{}{"images": item.Images}); err != nil {
		panic(err)
	}
	return nil
}
