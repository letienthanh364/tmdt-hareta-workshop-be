package itembiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/logger"
	"github.com/leductoan3082004/go-sdk/plugin/aws"
	"hareta/common"
	imagemodel "hareta/modules/image/model"
	itemmodel "hareta/modules/item/model"
	itemimagemodel "hareta/modules/item_image/model"
	userlikeitemmodel "hareta/modules/user_like_item/model"
)

type deleteStore interface {
	DeleteWithCondition(ctx context.Context, conditions map[string]interface{}) error
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*itemmodel.Item, error)
}
type deleteItemImageStore interface {
	DeleteWithCondition(ctx context.Context, conditions map[string]interface{}) error
	List(ctx context.Context, paging *common.Paging, conditions map[string]interface{}, moreInfo ...string) ([]itemimagemodel.ItemImage, error)
}
type favoriteStore interface {
	DeleteWithCondition(ctx context.Context, conditions map[string]interface{}) error
}
type imageStore interface {
	DeleteWithIds(ctx context.Context, ids []int64) error
}
type deleteBiz struct {
	store          deleteStore
	itemImageStore deleteItemImageStore
	logger         logger.Logger
	favoriteStore  favoriteStore
	imageStore     imageStore
	s3             aws.S3
}

func NewDeleteBiz(store deleteStore, itemImageStore deleteItemImageStore, favoriteStore favoriteStore, imageStore imageStore, s3 aws.S3) *deleteBiz {
	return &deleteBiz{
		store:          store,
		itemImageStore: itemImageStore,
		s3:             s3,
		logger:         logger.GetCurrent().GetLogger("ItemDeleteBiz"),
		imageStore:     imageStore,
		favoriteStore:  favoriteStore,
	}
}

func (biz *deleteBiz) Delete(ctx context.Context, data *itemmodel.ItemDelete) error {
	id, err := common.FromBase58(data.Id)
	if err != nil {
		return common.ErrInvalidRequest(err)
	}

	item, err := biz.store.FindDataWithCondition(ctx, map[string]interface{}{
		"id": id.GetLocalID(),
	}, "Avatar")
	if err != nil {
		biz.logger.WithSrc().Errorln(err)
		if err == common.RecordNotFound {
			return common.ErrEntityNotFound(itemmodel.EntityName, err)
		}
		return common.ErrCannotGetEntity(itemmodel.EntityName, err)
	}

	if err := biz.store.DeleteWithCondition(ctx, map[string]interface{}{
		"id": id.GetLocalID(),
	}); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return common.ErrCannotDeleteEntity(itemmodel.EntityName, err)
	}

	ls, err := biz.itemImageStore.List(ctx, &common.Paging{
		Page:  1,
		Limit: 100,
	}, map[string]interface{}{
		"item_id": id.GetLocalID(),
	}, "Image")

	files := make([]string, len(ls))
	for i, item := range ls {
		files[i] = "image/" + item.Image.FileName
	}
	if item.Avatar != nil {
		files = append(files, "image/"+item.Avatar.FileName)
	}

	if err := biz.s3.DeleteImages(ctx, files); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return common.ErrInternal(err)
	}

	if err != nil {
		biz.logger.WithSrc().Errorln(err)
		return common.ErrCannotListEntity(itemimagemodel.EntityName, err)
	}

	if err := biz.itemImageStore.DeleteWithCondition(ctx, map[string]interface{}{
		"item_id": id.GetLocalID(),
	}); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return common.ErrCannotDeleteEntity(itemimagemodel.EntityName, err)
	}

	if err := biz.favoriteStore.DeleteWithCondition(ctx, map[string]interface{}{
		"item_id": id.GetLocalID(),
	}); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return common.ErrCannotDeleteEntity(userlikeitemmodel.EntityName, err)
	}

	ids := make([]int64, len(ls))
	for i := range ls {
		ids[i] = ls[i].ImageId
	}
	if item.AvatarId > 0 {
		ids = append(ids, item.AvatarId)
	}
	if err := biz.imageStore.DeleteWithIds(ctx, ids); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return common.ErrCannotDeleteEntity(imagemodel.EntityName, err)
	}
	return nil
}
