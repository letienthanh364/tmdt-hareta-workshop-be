package cartstorage

import (
	"context"
	"demo/common"
	cartmodel "demo/modules/cart/model"
	"fmt"
	"gorm.io/gorm"
)

func (s *sqlStore) FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*cartmodel.Cart, error) {
	db := s.db.Table(cartmodel.Cart{}.TableName()).Where(condition)
	for i := range moreInfo {
		fmt.Println(moreInfo[i])
		db = db.Preload(moreInfo[i])
	}
	var data cartmodel.Cart
	if err := db.First(&data).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}
	return &data, nil
}
