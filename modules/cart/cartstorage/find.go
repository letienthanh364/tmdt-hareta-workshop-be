package cartstorage

import (
	"context"
	"demo/common"
	"demo/modules/cart/cartmodel"
	"gorm.io/gorm"
)

func (s *sqlStore) Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*cartmodel.CartModel, error) {
	db := s.db.Table(cartmodel.CartModel{}.TableName())
	for i := range moreInfo {
		db = db.Preload(moreInfo[i])
	}
	var item cartmodel.CartModel
	if err := db.Where(conditions).First(&item).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &item, nil
}
