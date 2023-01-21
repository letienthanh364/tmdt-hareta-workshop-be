package userstorage

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
)

func (s *sqlStore) Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error {
	db := s.db.Table(usermodel.UserModel{}.TableName())
	if err := db.Where(conditions).Updates(data).Error; err != nil {
		return common.ErrCannotUpdateEntity(common.CurrentUser, err)
	}
	return nil
}
