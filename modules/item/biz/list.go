package itembiz

import (
	"context"
	"hareta/common"
	itemmodel "hareta/modules/item/model"
)

type listStore interface {
	List(ctx context.Context, paging *common.Paging, conditions map[string]interface{}, lowerPrice, upperPrice int64, moreInfo ...string) ([]itemmodel.SimpleItem, error)
}
type listBiz struct {
	store listStore
}

func NewListBiz(store listStore) *listBiz {
	return &listBiz{store: store}
}

func (biz *listBiz) List(ctx context.Context, paging *common.Paging, data *itemmodel.ItemList) ([]itemmodel.SimpleItem, error) {
	conditions := map[string]interface{}{
		"type":         data.Type,
		"collection":   data.Collection,
		"category":     data.Category,
		"product_line": data.ProductLine,
	}
	if paging == nil {
		paging.Page = 1
		paging.Limit = 50
	}
	data.FulFill()
	paging.Fulfill()
	for key, value := range conditions {
		if value.(*string) == nil {
			delete(conditions, key)
		}
	}
	res, err := biz.store.List(ctx, paging, conditions, *data.LowerPrice, *data.UpperPrice, "Avatar")
	if err != nil {
		return nil, common.ErrCannotListEntity(itemmodel.EntityName, err)
	}
	for i := range res {
		res[i].Mask(false)
		if res[i].Quantity == 0 {
			res[i].Status = itemmodel.StatusOutOfStock
		}
		if res[i].Avatar != nil {
			res[i].Avatar.Mask(false)
		}
	}
	if len(res) > 0 {
		paging.NextCursor = res[len(res)-1].FakeId.String()
	}
	return res, nil
}
