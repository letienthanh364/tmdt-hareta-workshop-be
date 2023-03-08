package cartbiz

import "context"

type DeleteStore interface {
	Delete(ctx context.Context, userID int, itemID int) error
}

type DeleteBiz struct {
	store DeleteStore
}

func NewDeleteBiz(store DeleteStore) *DeleteBiz {
	return &DeleteBiz{
		store: store,
	}
}

func (s *DeleteBiz) Delete(ctx context.Context, userID int, itemID int) error {
	return s.store.Delete(ctx, userID, itemID)
}
