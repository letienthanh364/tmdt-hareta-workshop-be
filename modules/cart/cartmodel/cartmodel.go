package cartmodel

import "demo/common"

const EntityName = "cart"

type CartModel struct {
	common.SQLModel `json:",inline"`
	UserID          int `json:"user_id" gorm:"column:user_id"`
	ItemID          int `json:"item_id" gorm:"column:item_id"`
	Quantity        int `json:"quantity" gorm:"column:quantity"`
}

func (CartModel) TableName() string {
	return "cart"
}
