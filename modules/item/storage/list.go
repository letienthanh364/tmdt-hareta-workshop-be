package itemstorage

import (
	"context"
	"fmt"
	"hareta/appCommon"
	itemmodel "hareta/modules/item/model"
)

func (s *sqlStore) List(ctx context.Context, paging *appCommon.Paging, searchFilter *itemmodel.SearchFilter, priceFilter *itemmodel.PriceFilter, conditions map[string]interface{}, moreInfo ...string) ([]itemmodel.SimpleItem, error) {
	db := s.db.Table(itemmodel.Item{}.TableName()).Where(conditions).Where(
		fmt.Sprintf("%s.status != ?", itemmodel.Item{}.TableName()),
		itemmodel.StatusDeleted,
	)
	db = db.Where(
		fmt.Sprintf("%s.price >= ? and %s.price <= ?", itemmodel.Item{}.TableName(), itemmodel.Item{}.TableName()),
		*priceFilter.LowerPrice,
		*priceFilter.UpperPrice,
	).Order(fmt.Sprintf("%s.created_at desc", itemmodel.Item{}.TableName()))

	if searchFilter != nil && searchFilter.Name != nil {
		db = db.Where(
			fmt.Sprintf("%s.name LIKE ?", itemmodel.Item{}.TableName()),
			"%"+*searchFilter.Name+"%",
		)
	}
	if priceFilter != nil && priceFilter.Desc != nil {
		if *priceFilter.Desc {
			db = db.Order(fmt.Sprintf("%s.price desc", itemmodel.Item{}.TableName()))
		} else {
			db = db.Order(fmt.Sprintf("%s.price asc", itemmodel.Item{}.TableName()))
		}
	}
	if err := db.Count(&paging.Total).Error; err != nil {
		return nil, appCommon.ErrDB(err)
	}
	if v := paging.FakeCursor; v != "" {
		if uid, err := appCommon.FromBase58(v); err == nil {
			db = db.Where(
				fmt.Sprintf("%s.id > ?", itemmodel.Item{}.TableName()),
				uid.GetLocalID(),
			)
		}
	} else {
		db = db.Offset((paging.Page - 1) * paging.Limit)
	}
	result := make([]itemmodel.SimpleItem, 0)
	for i := range moreInfo {
		db = db.Joins(moreInfo[i])
	}
	if err := db.
		Limit(paging.Limit).
		Find(&result).Error; err != nil {
		return nil, appCommon.ErrDB(err)
	}
	return result, nil
}
