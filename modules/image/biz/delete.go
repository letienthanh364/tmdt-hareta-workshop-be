package uploadbiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/appCommon"
	imagemodel "hareta/modules/image/model"
)

type deleteStore interface {
	DeleteWithCondition(ctx context.Context, conditions map[string]interface{}) error
}

type deleteBiz struct {
	store  deleteStore
	logger logger.Logger
}

func NewDeleteBiz(store deleteStore) *deleteBiz {
	return &deleteBiz{store: store, logger: logger.GetCurrent().GetLogger("DeleteImageBiz")}
}

func (biz *deleteBiz) DeleteImage(ctx context.Context, filter *imagemodel.ImageDelete) error {
	id, err := appCommon.FromBase58(filter.ImageId)
	if err != nil {
		return appCommon.ErrInvalidRequest(err)
	}
	if err := biz.store.DeleteWithCondition(ctx, map[string]interface{}{
		"id": id.GetLocalID(),
	}); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return appCommon.ErrCannotDeleteEntity(imagemodel.EntityName, err)
	}
	return nil
}
