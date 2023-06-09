package userstorage

import (
	"context"
	"demo/common"
	usermodel "demo/modules/user/model"
)

func (s *sqlStore) DeleteDataWithCondition(ctx context.Context, conditions map[string]interface{}) error {
	db := s.db.Table(usermodel.User{}.TableName()).Where(conditions).Where("status != ?", usermodel.StatusDeleted)
	if err := db.Update("status", usermodel.StatusDeleted).Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
