package cartstorage

import (
	"context"
	"demo/common"
	"demo/modules/cart/cartmodel"
)

func (s *sqlStore) List(ctx context.Context, conditions map[string]interface{}, paging *common.Paging, moreInfo ...string) ([]cartmodel.CartModel, error) {
	db := s.db
	db = db.Table(cartmodel.CartModel{}.TableName()).Where(conditions).Where("quantity > ?", 0)

	if paging.NextCursor != "" {
		uid, err := common.FromBase58(paging.NextCursor)
		if err == nil {
			db = db.Where("id > ?", uid.GetLocalID())
		} else {
			db = db.Offset((paging.Page - 1) * paging.Limit)
		}
	} else {
		db = db.Offset((paging.Page - 1) * paging.Limit)
	}
	for i := range moreInfo {
		db = db.Preload(moreInfo[i])
	}
	var items []cartmodel.CartModel
	if err := db.Limit(paging.Limit).Find(&items).Error; err != nil {
		return nil, common.ErrDB(err)
	}
	return items, nil
}
