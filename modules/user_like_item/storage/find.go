package userlikeitemstorage

import (
	"context"
	"demo/common"
	userlikeitemmodel "demo/modules/user_like_item/model"
	"fmt"
	"gorm.io/gorm"
)

func (s *sqlStore) FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*userlikeitemmodel.UserLikeItem, error) {
	db := s.db.Table(userlikeitemmodel.UserLikeItem{}.TableName()).Where(condition)
	for i := range moreInfo {
		fmt.Println(moreInfo[i])
		db = db.Preload(moreInfo[i])
	}
	var data userlikeitemmodel.UserLikeItem
	if err := db.First(&data).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &data, nil
}
