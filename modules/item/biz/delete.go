package itembiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/appCommon"
	cartmodel "hareta/modules/cart/model"
	itemmodel "hareta/modules/item/model"
)

type deleteStore interface {
	SoftDelete(ctx context.Context, conditions map[string]interface{}) error
}
type cartStore interface {
	DeleteWithCondition(ctx context.Context, conditions map[string]interface{}) error
}
type deleteBiz struct {
	logger logger.Logger
	store  deleteStore
	cartStore
}

func NewDeleteBiz(store deleteStore, cartStore cartStore) *deleteBiz {
	return &deleteBiz{store: store, cartStore: cartStore, logger: logger.GetCurrent().GetLogger("CartDeleteBiz")}
}

func (biz *deleteBiz) Delete(ctx context.Context, itemDelete *itemmodel.ItemDelete) error {
	id, err := appCommon.FromBase58(itemDelete.Id)
	if err != nil {
		return appCommon.ErrInvalidRequest(err)
	}
	if err := biz.store.SoftDelete(ctx, map[string]interface{}{
		"id": id.GetLocalID(),
	}); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return appCommon.ErrCannotDeleteEntity(itemmodel.EntityName, err)
	}
	if err := biz.cartStore.DeleteWithCondition(ctx, map[string]interface{}{
		"item_id": id.GetLocalID(),
	}); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return appCommon.ErrCannotDeleteEntity(cartmodel.EntityName, err)
	}
	return nil
}
