package itemstorage

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
)

func (s *sqlStore) ListItemByIds(ctx context.Context, id []uint32) ([]itemmodel.ItemModel, error) {
	var data []itemmodel.ItemModel
	db := s.db
	if err := db.Where("id IN ?", id).Find(data).Error; err != nil {
		return nil, common.ErrDB(err)
	}
	return data, nil
}
