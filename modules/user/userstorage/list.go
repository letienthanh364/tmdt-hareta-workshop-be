package userstorage

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
)

func (s *sqlStore) List(ctx context.Context, conditions map[string]interface{}, paging *common.Paging) ([]usermodel.UserModel, error) {
	db := s.db
	db = db.Table(usermodel.UserModel{}.TableName()).Where(conditions)

	if paging.NextCursor != "" {
		uid, err := common.FromBase58(paging.NextCursor)
		if err == nil {
			db = db.Where("id > ?", uid.GetLocalID())
		} else {
			db = db.Offset((paging.Page - 1) * paging.Limit)
		}
	} else {
		db = db.Offset((paging.Page - 1) * paging.Limit)
	}
	var items []usermodel.UserModel
	if err := db.Limit(paging.Limit).Find(&items).Error; err != nil {
		return nil, common.ErrDB(err)
	}
	return items, nil
}
