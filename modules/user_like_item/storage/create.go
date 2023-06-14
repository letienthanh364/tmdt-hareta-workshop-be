package userlikeitemstorage

import (
	"context"
	"demo/common"
	userlikteitemmodel "demo/modules/user_like_item/model"
)

func (s *sqlStore) Create(ctx context.Context, data *userlikteitemmodel.UserLikeItem) error {
	db := s.db
	if err := db.Create(data).Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
