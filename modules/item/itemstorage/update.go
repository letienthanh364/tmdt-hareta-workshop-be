package itemstorage

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
)

func (s *sqlStore) Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error {
	db := s.db.Table(itemmodel.ItemModel{}.TableName())
	if err := db.Where(conditions).Updates(data).Error; err != nil {
		return common.ErrCannotUpdateEntity(itemmodel.EntityName, err)
	}
	return nil
}
