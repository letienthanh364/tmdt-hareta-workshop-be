package cartstorage

import (
	"context"
	"demo/common"
	cartmodel "demo/modules/cart/model"
)

func (s *sqlStore) Create(ctx context.Context, data *cartmodel.Cart) error {
	db := s.db
	if err := db.Create(data).Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
