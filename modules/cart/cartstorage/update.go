package cartstorage

import (
	"context"
	"demo/common"
	"demo/modules/cart/cartmodel"
)

func (s *sqlStore) Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error {
	db := s.db.Table(cartmodel.CartModel{}.TableName())
	if err := db.Where(conditions).Updates(data).Error; err != nil {
		return common.ErrCannotUpdateEntity(cartmodel.EntityName, err)
	}
	return nil
}
