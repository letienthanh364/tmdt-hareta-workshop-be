package itemlikestore

import (
	"context"
	"demo/common"
	"demo/modules/item_like/itemlikemodel"
)

func (s *sqlStore) Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error {
	db := s.db.Table(itemlikemodel.ItemLikeModel{}.TableName())
	if err := db.Where(conditions).Updates(data).Error; err != nil {
		return common.ErrCannotUpdateEntity(itemlikemodel.EntityName, err)
	}
	return nil
}
