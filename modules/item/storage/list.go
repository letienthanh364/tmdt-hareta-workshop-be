package itemstorage

import (
	"context"
	"hareta/appCommon"
	itemmodel "hareta/modules/item/model"
)

func (s *sqlStore) List(ctx context.Context, paging *appCommon.Paging, searchFilter *itemmodel.SearchFilter, priceFilter *itemmodel.PriceFilter, conditions map[string]interface{}, moreInfo ...string) ([]itemmodel.SimpleItem, error) {
	db := s.db.Table(itemmodel.Item{}.TableName()).Where(conditions).Where("status != ?", itemmodel.StatusDeleted)
	db = db.Where("price >= ? and price <= ?", *priceFilter.LowerPrice, *priceFilter.UpperPrice).Order("created_at desc")
	if searchFilter != nil && searchFilter.Name != nil {
		db = db.Where("name LIKE ?", "%"+*searchFilter.Name+"%")
	}
	if priceFilter != nil && priceFilter.Desc != nil {
		if *priceFilter.Desc {
			db = db.Order("price desc")
		} else {
			db = db.Order("price asc")
		}
	}
	if err := db.Count(&paging.Total).Error; err != nil {
		return nil, appCommon.ErrDB(err)
	}
	if v := paging.FakeCursor; v != "" {
		if uid, err := appCommon.FromBase58(v); err == nil {
			db = db.Where("id > ?", uid.GetLocalID())
		}
	} else {
		db = db.Offset((paging.Page - 1) * paging.Limit)
	}
	result := make([]itemmodel.SimpleItem, 0)
	for i := range moreInfo {
		db = db.Preload(moreInfo[i])
	}
	if err := db.
		Limit(paging.Limit).
		Find(&result).Error; err != nil {
		return nil, appCommon.ErrDB(err)
	}
	return result, nil
}
