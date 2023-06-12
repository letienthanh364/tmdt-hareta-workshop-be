package itemimagestorage

import (
	"context"
	"demo/common"
	itemimagemodel "demo/modules/item_image/model"
)

func (s *sqlStore) Create(ctx context.Context, data *itemimagemodel.ItemImage) error {
	db := s.db
	if err := db.Create(data).Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
