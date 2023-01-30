package usermodel

import (
	"demo/common"
	"demo/components/tokenprovider"
	"errors"
	"time"
)

const EntityName = "user"
const AuthenticationName = "authentication"

type UserModel struct {
	common.SQLModel `json:",inline"`
	Username        string     `json:"username" gorm:"column:username"`
	Role            string     `json:"-" gorm:"column:role;"`
	Name            string     `json:"name" gorm:"column:name;"`
	Password        string     `json:"password" gorm:"column:password"`
	Email           string     `json:"email" gorm:"column:email"`
	Avatar          string     `json:"avatar,omitempty" gorm:"column:avatar"`
	Salt            string     `json:"-" gorm:"column:salt"`
	Phone           string     `json:"phone" gorm:"column:phone"`
	Verified        bool       `json:"-" gorm:"column:verified;default:0;"`
	Code            string     `json:"code" gorm:"column:code"`
	Attempt         int        `json:"attempt" gorm:"column:attempt;default:0;"`
	LastSend        *time.Time `json:"last_send" gorm:"column:last_send"`
	LastRequired    *time.Time `json:"last_required" gorm:"column:last_required"`
	CodeRefreshPass string     `json:"code_refresh_pass" gorm:"column:code_refresh_pass"`
	AttemptRefresh  int        `json:"attempt_refresh" gorm:"column:attempt_refresh;default:0"`
}

type UserVerify struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type VerifyResData struct {
	Attempt int  `json:"attempt"`
	Success bool `json:"success"`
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
	Password    string `json:"password" gorm:"column:password"`
	NewPassword string `json:"new_password"`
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
	ErrUsernameExisted = common.NewCustomError(
		errors.New("username has already existed"),
		"username has already existed",
		"ErrUsernameExisted",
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
	EmailIsNotVerified = common.NewCustomError(
		errors.New("Email is not verified"),
		"Email is not verified", "EmailIsNotVerified")
	EmailHasBeenVerified = common.NewCustomError(
		errors.New("Email has been verified"),
		"Email has been verified", "EmailHasBeenVerified")
	CodeIsNotCorrectOrExpired = common.NewCustomError(
		errors.New("Your code is not correct or expired"),
		"Your code is not correct or expired", "CodeIsNotCorrectOrExpired")
	NumberOfTriesExceed = common.NewCustomError(errors.New("User has tried 3 times"),
		"User has tried 3 times",
		"NumberOfTriesExceed")
	ErrDurationTooShort = common.NewCustomError(errors.New("Duration required too short"),
		"duration required too short",
		"ErrDurationTooShort")
)
