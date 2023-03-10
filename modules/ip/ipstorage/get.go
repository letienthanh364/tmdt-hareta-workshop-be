package ipstorage

import (
	"context"
	"demo/common"
	"demo/modules/ip/ipmodel"
	"gorm.io/gorm"
)

func (s *sqlStore) Get(ctx context.Context, conditions map[string]interface{}) (*ipmodel.IpModel, error) {
	db := s.db

	var data ipmodel.IpModel
	if err := db.Table(ipmodel.IpModel{}.TableName()).Where(conditions).First(&data).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &data, nil

}
