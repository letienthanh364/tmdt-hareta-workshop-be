package userstorage

import (
	"context"
	"demo/common"
	usermodel "demo/modules/user/model"
	"gorm.io/gorm"
)

func (s *sqlStore) FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*usermodel.User, error) {
	db := s.db.Table(usermodel.User{}.TableName()).Where("status != ?", usermodel.StatusDeleted).Where(condition)
	for i := range moreInfo {
		db = db.Preload(moreInfo[i])
	}
	var data usermodel.User
	if err := db.First(&data).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &data, nil
}
