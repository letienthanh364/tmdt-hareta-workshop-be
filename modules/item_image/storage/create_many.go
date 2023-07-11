package itemimagestorage

import (
	"context"
	"hareta/common"
	itemimagemodel "hareta/modules/item_image/model"
)

func (s *sqlStore) CreateMany(ctx context.Context, data []*itemimagemodel.ItemImage) error {
	db := s.db
	if err := db.Create(data).Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
