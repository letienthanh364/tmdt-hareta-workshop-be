package ipstorage

import (
	"context"
	"demo/common"
	"demo/modules/ip/ipmodel"
	"gorm.io/gorm"
)

func (s *sqlStore) Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*ipmodel.IP, error) {
	db := s.db.Table(ipmodel.IP{}.TableName())
	for i := range moreInfo {
		db = db.Preload(moreInfo[i])
	}
	var data ipmodel.IP
	if err := db.Where(conditions).First(&data).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &data, nil
}
