package orderbiz

import (
	"context"
	"demo/common"
	"demo/modules/order/ordermodel"
)

type UpdateStore interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*ordermodel.OrderModel, error)
	Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}

type UpdateBiz struct {
	store UpdateStore
}

func NewUpdateBiz(store UpdateStore) *UpdateBiz {
	return &UpdateBiz{store: store}
}

func (biz *UpdateBiz) Update(ctx context.Context, orderID, status int) error {
	_, err := biz.store.Find(ctx, map[string]interface{}{"id": orderID})
	if err != nil {
		if err == common.RecordNotFound {
			return common.ErrEntityNotFound(ordermodel.EntityName, err)
		}
		return common.ErrCannotGetEntity(ordermodel.EntityName, err)
	}
	if err := biz.store.Update(ctx, map[string]interface{}{"id": orderID}, map[string]interface{}{"status": status}); err != nil {
		return common.ErrCannotUpdateEntity(ordermodel.EntityName, err)
	}
	return nil
}
