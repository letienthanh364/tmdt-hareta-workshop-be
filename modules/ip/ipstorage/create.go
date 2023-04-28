package ipstorage

import (
	"context"
	"demo/common"
	"demo/modules/ip/ipmodel"
)

func (s *sqlStore) Create(ctx context.Context, ip *ipmodel.IP) error {
	db := s.db.Begin()

	if err := db.Table(ipmodel.IP{}.TableName()).Create(ip).Error; err != nil {
		db.Rollback()
		return common.ErrDB(err)
	}

	if err := db.Commit().Error; err != nil {
		db.Rollback()
		return common.ErrDB(err)
	}

	return nil
}
