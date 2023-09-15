package itembiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/appCommon"
	localcache "hareta/local_cache"
	itemmodel "hareta/modules/item/model"
	"time"
)

type listGroupStore interface {
	NormalList(ctx context.Context, paging *appCommon.Paging, conditions map[string]interface{}, moreInfo ...string) ([]itemmodel.SimpleItem, error)
}

type listGroupBiz struct {
	store  listGroupStore
	logger logger.Logger
	cache  localcache.LocalCache
}

func NewListGroupBiz(store listGroupStore, cache localcache.LocalCache) *listGroupBiz {
	return &listGroupBiz{
		store:  store,
		logger: logger.GetCurrent().GetLogger("ItemListGroupBiz"),
		cache:  cache,
	}
}

func (biz *listGroupBiz) ListItemInGroup(ctx context.Context, paging *appCommon.Paging, filter *itemmodel.ItemListGroup) ([]itemmodel.SimpleItem, error) {
	id, err := appCommon.FromBase58(filter.Id)
	if err != nil {
		return nil, appCommon.ErrInvalidRequest(err)
	}

	key, _ := appCommon.JsonToString(paging, id)
	var list []itemmodel.SimpleItem
	if err := biz.cache.Get(ctx, key, &list); err == nil {
		return list, nil
	}

	res, err := biz.store.NormalList(ctx, paging, map[string]interface{}{
		"group_id": id.GetLocalID(),
	}, "Group", "Avatar")
	if err != nil {
		biz.logger.WithSrc().Errorln(err)
		return nil, appCommon.ErrCannotListEntity(itemmodel.EntityName, err)
	}
	for i := range res {
		res[i].Mask(false)
		if res[i].Avatar != nil {
			res[i].Avatar.Mask(false)
		}
		res[i].Group.Mask(false)
	}
	if res != nil && len(res) > 0 {
		paging.NextCursor = res[len(res)-1].FakeId.String()
	}

	biz.cache.SetNX(ctx, key, res, time.Second*30)
	return res, nil
}
