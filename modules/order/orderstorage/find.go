package orderstorage

import (
	"context"
	"demo/common"
	"demo/modules/order/ordermodel"
	"gorm.io/gorm"
)

func (s *sqlStore) Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*ordermodel.OrderModel, error) {
	db := s.db.Table(ordermodel.OrderModel{}.TableName())
	for i := range moreInfo {
		db = db.Preload(moreInfo[i])
	}
	var data ordermodel.OrderModel
	if err := db.Where(conditions).First(&data).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &data, nil
}
