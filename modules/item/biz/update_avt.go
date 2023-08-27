package itembiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/plugin/aws"
	"hareta/appCommon"
	imagemodel "hareta/modules/image/model"
	itemmodel "hareta/modules/item/model"
)

type updateAvtStore interface {
	UpdateWithCondition(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*itemmodel.Item, error)
}
type imgStore interface {
	DeleteWithCondition(ctx context.Context, conditions map[string]interface{}) error
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*imagemodel.Image, error)
}
type updateAvtBiz struct {
	store    updateAvtStore
	imgStore imgStore
	s3       aws.S3
}

func NewUpdateAvtBiz(store updateAvtStore, imgStore imgStore, s3 aws.S3) *updateAvtBiz {
	return &updateAvtBiz{store: store, imgStore: imgStore, s3: s3}
}

func (biz *updateAvtBiz) UpdateAvt(ctx context.Context, data *itemmodel.ItemAvtUpdate) error {
	id, err := appCommon.FromBase58(data.Id)
	if err != nil {
		return appCommon.ErrInvalidRequest(err)
	}
	item, err := biz.store.FindDataWithCondition(ctx, map[string]interface{}{"id": id.GetLocalID()})
	if err != nil {
		if err == appCommon.RecordNotFound {
			return appCommon.ErrEntityNotFound(itemmodel.EntityName, err)
		}
		return appCommon.ErrCannotGetEntity(itemmodel.EntityName, err)
	}

	if item.AvatarId != 0 {
		img, err := biz.imgStore.FindDataWithCondition(ctx, map[string]interface{}{"id": item.AvatarId})
		if err != nil {
			if err == appCommon.RecordNotFound {
				return appCommon.ErrEntityNotFound(imagemodel.EntityName, err)
			}
			return appCommon.ErrCannotGetEntity(imagemodel.EntityName, err)
		}
		if err := biz.imgStore.DeleteWithCondition(ctx, map[string]interface{}{"id": img.Id}); err != nil {
			return appCommon.ErrCannotDeleteEntity(imagemodel.EntityName, err)
		}

		if err := biz.s3.DeleteImages(ctx, []string{img.FileName}); err != nil {
			return appCommon.ErrInternal(err)
		}
	}

	if err := biz.store.UpdateWithCondition(ctx, map[string]interface{}{
		"id": id.GetLocalID(),
	}, map[string]interface{}{
		"avatar_id": data.ImageId,
	}); err != nil {
		return appCommon.ErrCannotUpdateEntity(itemmodel.EntityName, err)
	}
	return nil
}
