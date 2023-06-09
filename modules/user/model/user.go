package usermodel

import "demo/common"

const (
	EntityName = "user"
)
const (
	StatusActive = iota
	StatusDeleted
)

type User struct {
	common.SQLModel `json:",inline"`
	Username        string `json:"username" gorm:"column:username"`
	Email           string `json:"email" gorm:"column:email"`
	Password        string `json:"password" gorm:"column:password"`
	Role            string `json:"role" gorm:"column:role"`
	Phone           string `json:"phone" gorm:"column:phone"`
}

type UserCreate struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required"`
	Phone    string `json:"phone" binding:"required"`
}

func (User) TableName() string {
	return "user"
}

func (s *User) Mask(isAdmin bool) {
	s.GenUID(common.DbTypeUser)
}
