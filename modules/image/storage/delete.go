package imagestorage

import (
	"context"
	"hareta/common"
	imagemodel "hareta/modules/image/model"
)

func (s *sqlStore) DeleteWithCondition(ctx context.Context, conditions map[string]interface{}) error {
	db := s.db.Table(imagemodel.Image{}.TableName()).Where(conditions)
	db = db.Delete(&imagemodel.Image{})
	if db.Error != nil {
		return common.ErrDB(db.Error)
	}
	return nil
}
