package userstorage

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
	"gorm.io/gorm"
)

func (s *sqlStore) Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error) {
	db := s.db.Table(usermodel.UserModel{}.TableName())
	for i := range moreInfo {
		db = db.Preload(moreInfo[i])
	}
	var user usermodel.UserModel
	if err := db.Where(conditions).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &user, nil
}
