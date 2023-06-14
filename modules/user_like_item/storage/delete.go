package userlikeitemstorage

import (
	"context"
	"demo/common"
	userlikteitemmodel "demo/modules/user_like_item/model"
)

func (s *sqlStore) DeleteWithCondition(ctx context.Context, conditions map[string]interface{}) error {
	db := s.db.Table(userlikteitemmodel.UserLikeItem{}.TableName()).Where(conditions)
	db = db.Delete(&userlikteitemmodel.UserLikeItem{})
	if db.Error != nil {
		return common.ErrDB(db.Error)
	}
	return nil
}
