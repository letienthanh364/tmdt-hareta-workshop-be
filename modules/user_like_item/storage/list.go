package userlikeitemstorage

import (
	"context"
	"demo/common"
	userlikteitemmodel "demo/modules/user_like_item/model"
)

func (s *sqlStore) List(ctx context.Context, paging *common.Paging, conditions map[string]interface{}, moreInfo ...string) ([]userlikteitemmodel.UserLikeItem, error) {
	db := s.db.Table(userlikteitemmodel.UserLikeItem{}.TableName()).Where(conditions)
	if err := db.Count(&paging.Total).Error; err != nil {
		return nil, common.ErrDB(err)
	}
	if v := paging.FakeCursor; v != "" {
		if uid, err := common.FromBase58(v); err == nil {
			db = db.Where("id > ?", uid.GetLocalID())
		}
	} else {
		db = db.Offset((paging.Page - 1) * paging.Limit)
	}
	result := make([]userlikteitemmodel.UserLikeItem, 0)
	for i := range moreInfo {
		db = db.Preload(moreInfo[i])
	}
	if err := db.
		Limit(paging.Limit).
		Find(&result).Error; err != nil {
		return nil, common.ErrDB(err)
	}
	return result, nil
}
