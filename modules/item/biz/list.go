package itembiz

import (
	"context"
	"github.com/go-redis/redis/v8"
	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/appCommon"
	"hareta/local_cache"
	itemmodel "hareta/modules/item/model"
	"time"
)

type listStore interface {
	List(ctx context.Context, paging *appCommon.Paging, searchFilter *itemmodel.SearchFilter, priceFilter *itemmodel.PriceFilter, conditions map[string]interface{}, moreInfo ...string) ([]itemmodel.SimpleItem, error)
}
type listBiz struct {
	store  listStore
	logger logger.Logger
	cache  localcache.LocalCache
}

func NewListBiz(store listStore, cache localcache.LocalCache) *listBiz {
	return &listBiz{
		store:  store,
		logger: logger.GetCurrent().GetLogger("ListItemBiz"),
		cache:  cache,
	}
}

func (biz *listBiz) List(ctx context.Context, paging *appCommon.Paging, filter *itemmodel.ItemList, rdc *redis.Client) ([]itemmodel.SimpleItem, error) {
	conditions := make(map[string]interface{})
	filter.FulFill()
	paging.Fulfill()
	key, _ := appCommon.JsonToString(paging, filter)
	key = appCommon.RedisCacheItem + key

	var list []itemmodel.SimpleItem
	if err := biz.cache.Get(ctx, key, &list); err == nil {
		paging.Total = int64(len(list))
		return list, nil
	}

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

	biz.cache.SetNX(ctx, key, res, time.Second*30)

	return res, nil
}
