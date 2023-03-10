package ipstorage

import (
	"context"
	"demo/common"
	"demo/modules/ip/ipmodel"
)

func (s *sqlStore) Create(ctx context.Context, data *ipmodel.IpModel) error {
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
