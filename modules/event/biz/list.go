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
	if paging == nil {
		paging = &appCommon.Paging{
			Page:  1,
			Limit: 50,
		}
	}
	paging.Fulfill()
	res, err := biz.store.List(ctx, paging, nil, "Items", "Items.Item", "Items.Item.Avatar")
	if err != nil {
		biz.logger.Errorln(err)
		return nil, appCommon.ErrCannotListEntity(eventmodel.EntityName, err)
	}
	if len(res) == 0 {
		return []eventmodel.Event{}, nil
	}
	for i := range res {
		res[i].Mask(false)
	}
	for i := range res {
		for j := range res[i].Items {
			res[i].Items[j].Item.Mask(false)
		}
	}
	paging.NextCursor = res[len(res)-1].FakeId.String()
	return res, nil
}
