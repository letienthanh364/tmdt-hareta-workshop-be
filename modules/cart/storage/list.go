package cartstorage

import (
	"context"
	"demo/common"
	cartmodel "demo/modules/cart/model"
	itemmodel "demo/modules/item/model"
)

func (s *sqlStore) List(ctx context.Context, paging *common.Paging, conditions map[string]interface{}, moreInfo ...string) ([]cartmodel.Cart, error) {
	db := s.db.Table(itemmodel.Item{}.TableName()).Where(conditions)
	if err := db.Count(&paging.Total).Error; err != nil {
		return nil, common.ErrDB(err)
	}
	if v := paging.FakeCursor; v != "" {
		if uid, err := common.FromBase58(v); err == nil {
			db = db.Where("id > ?", uid.GetLocalID())
		}
	} else {
		db = db.Offset((paging.Page - 1) * paging.Limit)
	}
	result := make([]cartmodel.Cart, 0)
	for i := range moreInfo {
		db = db.Preload(moreInfo[i])
	}
	if err := db.
		Limit(paging.Limit).
		Find(&result).Error; err != nil {
		return nil, common.ErrDB(err)
	}
	return result, nil
}
