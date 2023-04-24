package itembiz

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
)

type DeleteStore interface {
	SoftDelete(ctx context.Context, condition map[string]interface{}) error
}

type DeleteBiz struct {
	store DeleteStore
}

func NewDeleteBiz(store DeleteStore) *DeleteBiz {
	return &DeleteBiz{store: store}
}

func (s *DeleteBiz) Delete(ctx context.Context, itemID uint32) error {
	if err := s.store.SoftDelete(ctx, map[string]interface{}{"id": itemID}); err != nil {
		return common.ErrCannotDeleteEntity(itemmodel.EntityName, err)
	}
	return nil
}
