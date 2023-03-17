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
	common.SQLModel     `json:",inline"`
	Username            string     `json:"username" gorm:"column:username" binding:"required,min=6,max=50"`
	Role                string     `json:"-" gorm:"column:role;"`
	Name                string     `json:"name" gorm:"column:name;" binding:"required,min=3,max=50"`
	Password            string     `json:"-" gorm:"column:password" binding:"required,min=6,max=50"`
	Email               string     `json:"email" gorm:"column:email" binding:"required,email"`
	Avatar              string     `json:"avatar,omitempty" gorm:"column:avatar"`
	Salt                string     `json:"-" gorm:"column:salt"`
	Phone               string     `json:"phone" gorm:"column:phone"`
	Verified            bool       `json:"-" gorm:"column:verified;default:0;"`
	VerifySlug          string     `json:"-" gorm:"column:verify_slug"`
	TimeResend          *time.Time `json:"-" gorm:"column:time_resend"`
	RefreshPasswordSlug string     `json:"-" gorm:"column:refresh_password_slug"`
	TimeResendPassword  *time.Time `json:"-" gorm:"column:time_resend_password"`
}

type SimpleUser struct {
	common.SQLModel `json:",inline"`
	Role            string `json:"-" gorm:"column:role;"`
	Name            string `json:"name" gorm:"column:name;" binding:"required,min=3,max=50"`
	Email           string `json:"email" gorm:"column:email" binding:"required,email"`
	Avatar          string `json:"avatar,omitempty" gorm:"column:avatar"`
	Phone           string `json:"phone" gorm:"column:phone"`
}

func (SimpleUser) TableName() string {
	return "user"
}

func (u *SimpleUser) Mask(isAdmin bool) {
	u.GenUID(common.DbTypeUser)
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
		"Username or password invalid",
		"ErrUsernameOrPasswordInvalid",
	)

	ErrEmailExisted = common.NewCustomError(
		errors.New("email has already existed"),
		"Email has already existed",
		"ErrEmailExisted",
	)
	ErrUsernameExisted = common.NewCustomError(
		errors.New("username has already existed"),
		"Username has already existed",
		"ErrUsernameExisted",
	)
	ErrIncorrectOldPassword = common.NewCustomError(
		errors.New("old password incorrect"),
		"Old password incorrect",
		"ErrIncorrectOldPassword",
	)
	ErrCannotChangePassword = common.NewCustomError(
		errors.New("can not change password"),
		"Can not change password",
		"ErrCannotChangePassword",
	)
	EmailIsNotVerified = common.NewCustomError(
		errors.New("Email is not verified"),
		"Email is not verified", "EmailIsNotVerified")
	EmailHasBeenVerified = common.NewCustomError(
		errors.New("Email has been verified"),
		"Email has been verified", "EmailHasBeenVerified")
	LinkIsExpired = common.NewCustomError(
		errors.New("Link is expired"),
		"Link is expired", "LinkIsExpired")
	NumberOfTriesExceed = common.NewCustomError(errors.New("User has tried 3 times"),
		"You have tried 5 times",
		"NumberOfTriesExceed")
	ErrDurationTooShort = common.NewCustomError(errors.New("Duration required too short"),
		"You must wait for 1 minute to resend your code",
		"ErrDurationTooShort")
)
