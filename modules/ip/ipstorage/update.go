package ipstorage

import (
	"context"
	"demo/common"
	"demo/modules/ip/ipmodel"
)

func (s *sqlStore) Update(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error {
	db := s.db
	if err := db.Where(ipmodel.IpModel{}.TableName()).Where(conditions).Updates(data).Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
