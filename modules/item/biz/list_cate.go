package itembiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/logger"
	itemmodel "hareta/modules/item/model"
)

type listCategoryStore interface {
	ListCategory(ctx context.Context) ([]string, error)
}

type listCategoryBiz struct {
	store  listCategoryStore
	logger logger.Logger
}

func NewListCategoryBiz(store listCategoryStore) *listCategoryBiz {
	return &listCategoryBiz{store: store, logger: logger.GetCurrent().GetLogger("ListCategoryBiz")}
}

func (biz *listCategoryBiz) ListCategory(ctx context.Context) ([]string, error) {
	res, err := biz.store.ListCategory(ctx)
	if err != nil {
		return nil, itemmodel.ErrCannotListCategory
	}
	return res, nil
}
