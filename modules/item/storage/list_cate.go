package itemstorage

import (
	"context"
	"hareta/common"
	itemmodel "hareta/modules/item/model"
)

func (s *sqlStore) ListCategory(ctx context.Context) ([]string, error) {
	db := s.db.Table(itemmodel.Item{}.TableName())
	var result []string
	if err := db.Distinct("category").Pluck("category", &result).Error; err != nil {
		return nil, common.ErrDB(err)
	}
	return result, nil
}
