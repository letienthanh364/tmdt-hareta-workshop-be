package passwordrecoverymodel

import "hareta/appCommon"

const EntityName = "PasswordRecovery"

type PasswordRecovery struct {
	appCommon.SQLModel `json:",inline"`
	Email              string `json:"email" gorm:"column:email"`
	Slug               string `json:"slug" gorm:"column:slug"`
}

func (PasswordRecovery) TableName() string {
	return "password_recovery"
}

func (s *PasswordRecovery) Mask(isAdmin bool) {
	s.GenUID(appCommon.DbTypeUserForgotPassword)
}

type UserRecreatePassword struct {
	Email string `json:"email" binding:"required"`
}
