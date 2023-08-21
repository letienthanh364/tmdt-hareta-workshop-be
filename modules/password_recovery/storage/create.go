package passwordrecoverystorage

import (
	"context"
	"hareta/appCommon"
	passwordrecoverymodel "hareta/modules/password_recovery/model"
)

func (s *sqlStore) Create(ctx context.Context, user *passwordrecoverymodel.PasswordRecovery) error {
	db := s.db
	if err := db.Create(user).Error; err != nil {
		return appCommon.ErrDB(err)
	}
	return nil
}
