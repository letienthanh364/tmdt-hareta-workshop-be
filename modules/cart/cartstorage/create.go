package cartstorage

import (
	"context"
	"demo/common"
	"demo/modules/cart/cartmodel"
)

func (s *sqlStore) Create(ctx context.Context, data *cartmodel.CartModel) error {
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
