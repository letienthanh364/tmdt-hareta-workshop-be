package itemstorage

import (
	"context"
	"hareta/common"
	itemmodel "hareta/modules/item/model"
)

func (s *sqlStore) UpdateWithCondition(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error {
	db := s.db.Table(itemmodel.Item{}.TableName()).Where(conditions).Updates(data)
	if err := db.Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
