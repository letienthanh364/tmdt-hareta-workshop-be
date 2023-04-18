package itembiz

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
)

type ImageDeleteStore interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*itemmodel.ItemModel, error)
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}

type ImageDeleteBiz struct {
	store ImageDeleteStore
}

func NewImageDeleteBiz(store ImageDeleteStore) *ImageDeleteBiz {
	return &ImageDeleteBiz{store: store}
}

func (biz *ImageDeleteBiz) DeleteImage(ctx context.Context, id int, image *common.Image) error {
	item, err := biz.store.Find(ctx, map[string]interface{}{"id": id})
	if err != nil {
		if err == common.RecordNotFound {
			return common.ErrEntityNotFound(itemmodel.EntityName, err)
		}
		return common.ErrCannotGetEntity(itemmodel.EntityName, err)
	}

	if item.Images == nil {
		return common.ErrCannotFindImage
	}

	var index int
	index = -1
	for i := range *item.Images {
		if (*item.Images)[i] == *image {
			index = i
			break
		}
	}
	if index == -1 {
		return common.ErrCannotFindImage
	}
	*item.Images = append((*item.Images)[:index], (*item.Images)[index+1:]...)
	if err := biz.store.Update(ctx, map[string]interface{}{"id": id}, map[string]interface{}{"images": item.Images}); err != nil {
		return common.ErrCannotUpdateEntity(itemmodel.EntityName, err)
	}
	return nil
}
