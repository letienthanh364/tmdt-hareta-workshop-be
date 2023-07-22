package itemstorage

import (
	"context"
	"hareta/common"
	itemmodel "hareta/modules/item/model"
)

func (s *sqlStore) ListType(ctx context.Context, Type string) ([]string, error) {
	db := s.db
	var result []string
	if err := db.Table(itemmodel.Item{}.TableName()).Distinct(Type).Find(&result).Error; err != nil {
		return nil, common.ErrDB(err)
	}
	return result, nil
}
