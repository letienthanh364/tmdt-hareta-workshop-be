package itemlikestore

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
	"demo/modules/item_like/itemlikemodel"
	"gorm.io/gorm"
)

func (s *sqlStore) Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*itemlikemodel.ItemLikeModel, error) {
	db := s.db.Table(itemmodel.ItemModel{}.TableName())
	for i := range moreInfo {
		db = db.Preload(moreInfo[i])
	}
	var data itemlikemodel.ItemLikeModel
	if err := db.Where(conditions).First(&data).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &data, nil
}
