package cartstorage

import (
	"context"
	"hareta/common"
	cartmodel "hareta/modules/cart/model"
)

func (s *sqlStore) UpdateWithCondition(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error {
	db := s.db.Table(cartmodel.Cart{}.TableName()).Where(conditions).Updates(data)
	if err := db.Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
