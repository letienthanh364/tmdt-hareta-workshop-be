package itembiz

import (
	"context"
	"hareta/common"
	itemmodel "hareta/modules/item/model"
)

type updateStore interface {
	Update(ctx context.Context, conditions map[string]interface{}, data *itemmodel.ItemUpdate) error
}
type updateBiz struct {
	store updateStore
}

func NewUpdateBiz(store updateStore) *updateBiz {
	return &updateBiz{store: store}
}

func (biz *updateBiz) Update(ctx context.Context, data *itemmodel.ItemUpdate) error {
	id, err := common.FromBase58(data.Id)
	if err != nil {
		return common.ErrInvalidRequest(err)
	}
	avtId, err := common.FromBase58(data.AvatarFakeId)
	if err != nil {
		return common.ErrInvalidRequest(err)
	}
	data.AvatarId = int64(avtId.GetLocalID())
	if err := biz.store.Update(ctx, map[string]interface{}{"id": id.GetLocalID()}, data); err != nil {
		return common.ErrCannotUpdateEntity(itemmodel.EntityName, err)
	}
	return nil
}
