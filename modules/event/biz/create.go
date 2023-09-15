package eventbiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/appCommon"
	eventmodel "hareta/modules/event/model"
)

type createStore interface {
	Create(ctx context.Context, data *eventmodel.Event) error
}
type createBiz struct {
	store  createStore
	logger logger.Logger
}

func NewCreateBiz(store createStore) *createBiz {
	return &createBiz{store: store, logger: logger.GetCurrent().GetLogger("CreateEventBiz")}
}

func (biz *createBiz) Create(ctx context.Context, data *eventmodel.EventCreate) (*eventmodel.Event, error) {
	event := &eventmodel.Event{
		DateStart:      data.DateStart,
		DateEnd:        data.DateEnd,
		OverallContent: data.OverallContent,
		DetailContent:  data.DetailContent,
		Discount:       data.Discount,
	}

	if err := biz.store.Create(ctx, event); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return nil, appCommon.ErrCannotCreateEntity(eventmodel.EntityName, err)
	}

	return event, nil
}
