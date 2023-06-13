package cartmodel

import (
	"demo/common"
	itemmodel "demo/modules/item/model"
	usermodel "demo/modules/user/model"
)

const EntityName = "cart"
const (
	StatusActive = iota
	StatusDeleted
)

type Cart struct {
	common.SQLModel `json:",inline"`
	UserId          int64           `json:"user_id" gorm:"column:user_id"`
	ItemId          int64           `json:"item_id" gorm:"column:item_id"`
	Quantity        int64           `json:"quantity" gorm:"column:quantity"`
	User            *usermodel.User `json:"-" gorm:"references:UserId;foreignKey:Id;"`
	Item            *itemmodel.Item `json:"item" gorm:"references:ItemId;foreignKey:Id;"`
}

func (Cart) TableName() string {
	return "cart"
}

func (s *Cart) Mask(isAdmin bool) {
	s.GenUID(common.DbTypeCart)
}
