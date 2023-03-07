package itemstorage

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
	"gorm.io/gorm"
)

func (s *sqlStore) Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*itemmodel.ItemModel, error) {
	db := s.db.Table(itemmodel.ItemModel{}.TableName())
	for i := range moreInfo {
		db = db.Preload(moreInfo[i])
	}
	var item itemmodel.ItemModel
	if err := db.Where(conditions).First(&item).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &item, nil
}
