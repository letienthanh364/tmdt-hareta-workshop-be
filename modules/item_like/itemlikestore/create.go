package itemlikestore

import (
	"context"
	"demo/common"
	"demo/modules/item_like/itemlikemodel"
)

func (s *sqlStore) Create(ctx context.Context, data *itemlikemodel.ItemLikeModel) error {
	db := s.db.Begin()

	if err := db.Table(data.TableName()).Create(data).Error; err != nil {
		db.Rollback()
		return common.ErrDB(err)
	}

	if err := db.Commit().Error; err != nil {
		db.Rollback()
		return common.ErrDB(err)
	}

	return nil
}
