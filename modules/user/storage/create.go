package userstorage

import (
	"context"
	"demo/common"
	usermodel "demo/modules/user/model"
)

func (s *sqlStore) Create(ctx context.Context, user *usermodel.User) error {
	db := s.db
	if err := db.Create(user).Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
