package uploadbiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/appCommon"
	imagemodel "hareta/modules/image/model"
)

type listStore interface {
	List(ctx context.Context, paging *appCommon.Paging, conditions map[string]interface{}, moreInfo ...string) ([]imagemodel.Image, error)
}
type listBiz struct {
	store  listStore
	logger logger.Logger
}

func NewListBiz(store listStore) *listBiz {
	return &listBiz{
		store:  store,
		logger: logger.GetCurrent().GetLogger("ImageListBiz"),
	}
}

func (biz *listBiz) ListDataWithCondition(ctx context.Context, filter *imagemodel.ImageList, paging *appCommon.Paging, moreInfo ...string) ([]imagemodel.Image, error) {
	filter.FulFill()
	paging.Fulfill()

	conditions := map[string]interface{}{}
	if filter.TimeFrom != nil {
		conditions["created_at"] = map[string]interface{}{
			"$gte": *filter.TimeFrom,
		}
	}
	if filter.TimeTo != nil {
		conditions["created_at"] = map[string]interface{}{
			"$lte": *filter.TimeTo,
		}
	}

	result, err := biz.store.List(ctx, paging, conditions, moreInfo...)
	if err != nil {
		biz.logger.WithSrc().Errorln(err)
		return []imagemodel.Image{}, appCommon.ErrCannotListEntity(imagemodel.EntityName, err)
	}
	return result, nil
}
