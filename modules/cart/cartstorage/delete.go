package cartstorage

import (
	"context"
	"demo/modules/cart/cartmodel"
)

func (s *sqlStore) Delete(ctx context.Context, userID int, itemID int) error {
	db := s.db
	if err := db.Where("user_id = ? AND item_id = ?", userID, itemID).Delete(&cartmodel.CartModel{}).Error; err != nil {
		return err
	}
	return nil
}
