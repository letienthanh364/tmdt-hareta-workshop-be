package itembiz

import (
	"context"
	"github.com/go-redis/redis/v8"
	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/appCommon"
	itemmodel "hareta/modules/item/model"
	"time"
)

type listStore interface {
	List(ctx context.Context, paging *appCommon.Paging, searchFilter *itemmodel.SearchFilter, priceFilter *itemmodel.PriceFilter, conditions map[string]interface{}, moreInfo ...string) ([]itemmodel.SimpleItem, error)
}
type listBiz struct {
	store  listStore
	logger logger.Logger
}

func NewListBiz(store listStore) *listBiz {
	return &listBiz{store: store, logger: logger.GetCurrent().GetLogger("ListItemBiz")}
}

func (biz *listBiz) List(ctx context.Context, paging *appCommon.Paging, filter *itemmodel.ItemList, rdc *redis.Client) ([]itemmodel.SimpleItem, error) {
	key, err := appCommon.JsonToString(filter)
	key = appCommon.RedisCacheItem + key
	if err != nil {
		return nil, appCommon.ErrInternal(err)
	}

	val, err := rdc.Get(ctx, key).Result()
	if err == nil {
		var list []itemmodel.SimpleItem
		if err := appCommon.StringToJson(val, &list); err != nil {
			return nil, appCommon.ErrInternal(err)
		}

		return list, nil
	}

	conditions := make(map[string]interface{})
	filter.FulFill()
	paging.Fulfill()
	if filter.Type != nil {
		conditions["type"] = *filter.Type
	}
	if filter.Category != nil {
		conditions["category"] = *filter.Category
	}
	if filter.Collection != nil {
		conditions["collection"] = *filter.Collection
	}
	if filter.ProductLine != nil {
		conditions["product_line"] = *filter.ProductLine
	}
	if filter.Tag != nil {
		conditions["tag"] = *filter.Tag
	}
	conditions["default"] = 1
	res, err := biz.store.List(ctx, paging, &filter.SearchFilter, &filter.PriceFilter, conditions, "Avatar", "Group")
	if err != nil {
		biz.logger.WithSrc().Error(err)
		return []itemmodel.SimpleItem{}, appCommon.ErrCannotListEntity(itemmodel.EntityName, err)
	}
	if len(res) == 0 {
		return []itemmodel.SimpleItem{}, nil
	}
	for i := range res {
		res[i].Mask(false)
		if res[i].Avatar != nil {
			res[i].Avatar.Mask(false)
		}
		res[i].Group.Mask(false)
		res[i].HideSensitiveData()
	}
	if len(res) > 0 {
		paging.NextCursor = res[len(res)-1].FakeId.String()
	}

	value, err := appCommon.JsonToString(res)
	if err == nil {
		rdc.SetNX(ctx, key, value, time.Second*30)
	}

	return res, nil
}
