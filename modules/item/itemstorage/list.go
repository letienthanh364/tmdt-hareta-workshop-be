package itemstorage

import (
	"context"
	"demo/common"
	"demo/modules/item/itemmodel"
)

func (s *sqlStore) List(ctx context.Context, conditions map[string]interface{}, paging *common.Paging) ([]itemmodel.ItemModel, error) {
	db := s.db
	db = db.Table(itemmodel.ItemModel{}.TableName()).Where(conditions)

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
	var items []itemmodel.ItemModel
	if err := db.Limit(paging.Limit).Find(&items).Error; err != nil {
		return nil, common.ErrDB(err)
	}
	return items, nil
}
