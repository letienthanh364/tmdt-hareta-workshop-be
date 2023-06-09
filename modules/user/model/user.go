package usermodel

import (
	"demo/common"
	"errors"
)

const (
	EntityName = "user"
)
const (
	StatusNotVerified = iota
	StatusVerified
)

type User struct {
	common.SQLModel `json:",inline"`
	Name            string        `json:"name" column:"name"`
	Email           string        `json:"email" gorm:"column:email"`
	Password        string        `json:"password" gorm:"column:password"`
	Salt            string        `json:"salt"`
	Role            string        `json:"role" gorm:"column:role"`
	Phone           string        `json:"phone" gorm:"column:phone"`
	AvatarId        int64         `json:"avatar_id" gorm:"column:avatar_id"`
	Avatar          *common.Image `json:"avatar"`
}

type UserCreate struct {
	Email string `json:"email" binding:"required"`
	Name  string `json:"name" binding:"required"`

	Password string `json:"password" binding:"required"`
	Phone    string `json:"phone" binding:"required"`
}
type UserLogin struct {
	Email    string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (User) TableName() string {
	return "user"
}

func (s *User) Mask(isAdmin bool) {
	s.GenUID(common.DbTypeUser)
}

var (
	ErrUsernameExisted = common.NewCustomError(
		errors.New("Username Existed"),
		"Username Existed",
		"ErrUsernameExisted",
	)
	ErrEmailExisted = common.NewCustomError(
		errors.New("Email Existed"),
		"Email Existed",
		"ErrEmailExisted",
	)
	ErrEmailNotVerified = common.NewCustomError(
		errors.New("Email is not verified"),
		"Email is not verified",
		"ErrEmailNotVerified",
	)
	ErrUsernameOrPasswordInvalid = common.NewCustomError(
		errors.New("username or password is invalid"),
		"username or password is invalid",
		"ErrUsernameOrPasswordInvalid",
	)
)
