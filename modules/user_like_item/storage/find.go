package userlikeitemstorage

import (
	"context"
	"demo/common"
	userlikteitemmodel "demo/modules/user_like_item/model"
	"fmt"
	"gorm.io/gorm"
)

func (s *sqlStore) FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*userlikteitemmodel.UserLikeItem, error) {
	db := s.db.Table(userlikteitemmodel.UserLikeItem{}.TableName()).Where(condition)
	for i := range moreInfo {
		fmt.Println(moreInfo[i])
		db = db.Preload(moreInfo[i])
	}
	var data userlikteitemmodel.UserLikeItem
	if err := db.First(&data).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &data, nil
}
