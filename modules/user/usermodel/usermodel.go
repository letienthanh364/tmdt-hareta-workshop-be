package usermodel

import (
	"demo/common"
	"demo/components/tokenprovider"
	"errors"
)

const EntityName = "user"

type UserModel struct {
	common.SQLModel `json:",inline"`
	Role            string `json:"-" gorm:"column:role;"`
	Name            string `json:"name" gorm:"column:name;"`
	Password        string `json:"password" gorm:"column:password"`
	Email           string `json:"email" gorm:"column:email"`
	Avatar          string `json:"avatar,omitempty" gorm:"column:avatar"`
	Salt            string `json:"-" gorm:"column:salt"`
	Phone           string `json:"phone" gorm:"column:phone"`
	SessionID       int    `json:"session_id" gorm:"column:session_id"`
}

func (UserModel) TableName() string {
	return "user"
}

type Account struct {
	AccessToken  *tokenprovider.Token `json:"access_token"`
	RefreshToken *tokenprovider.Token `json:"refresh_token"`
}

func (u *UserModel) Mask(isAdmin bool) {
	u.GenUID(common.DbTypeUser)
}

type UserLogin struct {
	Email    string `json:"email" form:"email" gorm:"column:email;"`
	Password string `json:"password" form:"password" gorm:"column:password;"`
}
type UserChangePassword struct {
	Email       string `json:"email" gorm:"column:email"`
	Password    string `json:"password" gorm:"column:password"`
	OldPassword string `json:"old_password"`
}

func NewAccount(at, rt *tokenprovider.Token) *Account {
	return &Account{
		AccessToken:  at,
		RefreshToken: rt,
	}
}

var (
	ErrUsernameOrPasswordInvalid = common.NewCustomError(
		errors.New("username or password invalid"),
		"username or password invalid",
		"ErrUsernameOrPasswordInvalid",
	)

	ErrEmailExisted = common.NewCustomError(
		errors.New("email has already existed"),
		"email has already existed",
		"ErrEmailExisted",
	)

	ErrIncorrectOldPassword = common.NewCustomError(
		errors.New("old password incorrect"),
		"old password incorrect",
		"ErrIncorrectOldPassword",
	)
	ErrCannotChangePassword = common.NewCustomError(
		errors.New("can not change password"),
		"can not change password",
		"ErrCannotChangePassword",
	)
)
