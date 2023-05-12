package orderstorage

import (
	"context"
	"demo/common"
	"demo/modules/order/ordermodel"
)

func (s *sqlStore) List(ctx context.Context, conditions map[string]interface{}, paging *common.Paging) ([]ordermodel.OrderModel, error) {
	db := s.db
	db = db.Table(ordermodel.OrderModel{}.TableName()).Where(conditions)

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
	var orders []ordermodel.OrderModel
	if err := db.Limit(paging.Limit).Find(&orders).Error; err != nil {
		return nil, common.ErrDB(err)
	}
	return orders, nil
}
