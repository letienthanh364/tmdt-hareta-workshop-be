package orderstorage

import (
	"context"
	"demo/common"
	"demo/modules/order/ordermodel"
)

func (s *sqlStore) Create(ctx context.Context, data *ordermodel.OrderModel) error {
	db := s.db.Begin()

	if err := db.Table(data.TableName()).Create(data).Error; err != nil {
		db.Rollback()
		return common.ErrDB(err)
	}

	if err := db.Commit().Error; err != nil {
		db.Rollback()
		return common.ErrDB(err)
	}

	return nil
}
