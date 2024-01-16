package eventbiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/appCommon"
	eventmodel "hareta/modules/event/model"
)

type listStore interface {
	List(ctx context.Context, paging *appCommon.Paging, conditions map[string]interface{}, moreInfo ...string) ([]eventmodel.Event, error)
}
type listBiz struct {
	store  listStore
	logger logger.Logger
}

func NewListBiz(store listStore) *listBiz {
	return &listBiz{
		store:  store,
		logger: logger.GetCurrent().GetLogger("EventListBiz"),
	}
}

func (biz *listBiz) List(ctx context.Context, paging *appCommon.Paging) ([]eventmodel.Event, error) {
	res, err := biz.store.List(ctx, paging, nil)
	if err != nil {
		biz.logger.Errorln(err)
		return nil, appCommon.ErrCannotListEntity(eventmodel.EntityName, err)
	}
	return res, nil
}
