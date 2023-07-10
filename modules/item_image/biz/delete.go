package itemimagebiz

import (
	"context"
	"hareta/common"
	itemimagemodel "hareta/modules/item_image/model"
)

type deleteStore interface {
	DeleteWithCondition(ctx context.Context, conditions map[string]interface{}) error
}

type deleteBiz struct {
	store deleteStore
}

func NewDeleteBiz(store deleteStore) *deleteBiz {
	return &deleteBiz{store: store}
}

func (biz *deleteBiz) Delete(ctx context.Context, data *itemimagemodel.ItemDelete) error {
	id, err := common.FromBase58(data.Id)
	if err != nil {
		return common.ErrInvalidRequest(err)
	}
	if err := biz.store.DeleteWithCondition(ctx, map[string]interface{}{"id": id.GetLocalID()}); err != nil {
		return common.ErrCannotDeleteEntity(itemimagemodel.EntityName, err)
	}
	return nil

}
