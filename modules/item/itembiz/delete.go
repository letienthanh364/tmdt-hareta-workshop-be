package itembiz

import (
	"context"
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
	return s.store.SoftDelete(ctx, map[string]interface{}{"item_id": itemID})
}
