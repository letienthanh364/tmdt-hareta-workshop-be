package itemstorage

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"hareta/common"
	itemmodel "hareta/modules/item/model"
)

func (s *sqlStore) FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*itemmodel.Item, error) {
	db := s.db.Table(itemmodel.Item{}.TableName()).Where(condition)
	for i := range moreInfo {
		fmt.Println(moreInfo[i])
		db = db.Preload(moreInfo[i])
	}
	var data itemmodel.Item
	if err := db.First(&data).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &data, nil
}
