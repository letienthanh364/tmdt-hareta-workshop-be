package itemlikestore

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
	var data itemmodel.ItemModel
	if err := db.Where(conditions).First(&data).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &data, nil
}
