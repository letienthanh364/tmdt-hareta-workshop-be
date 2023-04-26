package cartstorage

import (
	"context"
	"demo/common"
	"demo/modules/cart/cartmodel"
)

func (s *sqlStore) SoftDelete(ctx context.Context, userID int, itemID int) error {
	db := s.db
	if err := db.Table(cartmodel.CartModel{}.TableName()).
		Where("user_id = ? AND item_id = ?", userID, itemID).
		Updates(map[string]interface{}{"status": 0, "quantity": 0}).Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
