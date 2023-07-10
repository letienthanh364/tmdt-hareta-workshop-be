package itemstorage

import (
	"context"
	"hareta/common"
	itemmodel "hareta/modules/item/model"
)

func (s *sqlStore) Create(ctx context.Context, data *itemmodel.Item) error {
	db := s.db
	if err := db.Create(data).Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
