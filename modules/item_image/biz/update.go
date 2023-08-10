package itemimagebiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/common"
	itemimagemodel "hareta/modules/item_image/model"
)

type updateStore interface {
	UpdateWithCondition(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}
type updateBiz struct {
	store  updateStore
	logger logger.Logger
}

func NewUpdateBiz(store updateStore) *updateBiz {
	return &updateBiz{store: store, logger: logger.GetCurrent().GetLogger("ItemImageUpdateBiz")}
}

func (biz *updateBiz) Update(ctx context.Context, data *itemimagemodel.ItemUpdate) error {
	id, err := common.FromBase58(data.Id)
	if err != nil {
		return common.ErrInvalidRequest(err)
	}
	if err := biz.store.UpdateWithCondition(ctx, map[string]interface{}{
		"id": id.GetLocalID(),
	}, map[string]interface{}{
		"color": data.Color,
	}); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return common.ErrCannotUpdateEntity(itemimagemodel.EntityName, err)
	}
	return nil
}
