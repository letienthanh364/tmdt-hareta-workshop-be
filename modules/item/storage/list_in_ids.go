package itemstorage

import (
	"context"
	"hareta/appCommon"
	cartmodel "hareta/modules/cart/model"
	itemmodel "hareta/modules/item/model"
)

func (s *sqlStore) ListInIds(ctx context.Context, ids []int64, moreInfo ...string) ([]itemmodel.Item, error) {
	db := s.db.Table(cartmodel.Cart{}.TableName()).Where("status != ?", itemmodel.StatusDeleted)
	for i := range moreInfo {
		db = db.Preload(moreInfo[i])
	}
	var result []itemmodel.Item

	if err := db.Where("id IN ?", ids).Find(&result).Error; err != nil {
		return nil, appCommon.ErrDB(err)
	}
	return result, nil
}
