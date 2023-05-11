package orderstorage

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
	"demo/modules/order/ordermodel"
)

func (s *sqlStore) Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error {
	db := s.db.Table(ordermodel.OrderModel{}.TableName())
	if err := db.Where(conditions).Updates(data).Error; err != nil {
		return common.ErrCannotUpdateEntity(itemmodel.EntityName, err)
	}
	return nil
}
