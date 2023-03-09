package itemstorage

import (
	"context"
	"demo/common"
)

func (s *sqlStore) SoftDelete(ctx context.Context, condition map[string]interface{}) error {
	db := s.db
	if err := db.Where(condition).Updates(map[string]interface{}{"status": 0}).Error; err != nil {
		return common.ErrDB(err)
	}
	return nil
}
