package imagestorage

import (
	"context"
	"demo/common"
	imagemodel "demo/modules/image/model"
)

func (s *sqlStore) Create(ctx context.Context, data *imagemodel.Image) error {
	db := s.db
	if err := db.Create(data).Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
