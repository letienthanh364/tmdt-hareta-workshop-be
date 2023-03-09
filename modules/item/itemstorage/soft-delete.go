package itemstorage

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
)

func (s *sqlStore) SoftDelete(ctx context.Context, condition map[string]interface{}) error {
	db := s.db
	if err := db.Table(itemmodel.ItemModel{}.TableName()).Where(condition).Updates(map[string]interface{}{"status": 0}).Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
