package eventbiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/appCommon"
	eventmodel "hareta/modules/event/model"
)

type updateStore interface {
	UpdateEvent(ctx context.Context, id int64, data *eventmodel.EventUpdate) error
}
type updateBiz struct {
	store  updateStore
	logger logger.Logger
}

func NewUpdateBiz(store updateStore) *updateBiz {
	return &updateBiz{
		store:  store,
		logger: logger.GetCurrent().GetLogger("EventUpdateBiz"),
	}
}

func (biz *updateBiz) Update(ctx context.Context, data *eventmodel.EventUpdate) error {
	id, err := appCommon.FromBase58(data.Id)
	if err != nil {
		return appCommon.ErrInvalidRequest(err)
	}
	if err := biz.store.UpdateEvent(ctx, int64(id.GetLocalID()), data); err != nil {
		biz.logger.Errorln(err)
		return appCommon.ErrCannotUpdateEntity(eventmodel.EntityName, err)
	}
	return nil
}
