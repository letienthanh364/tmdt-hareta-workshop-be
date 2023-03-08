package cartmodel

import (
	"demo/common"
	"demo/modules/item/itemmodel"
)

const EntityName = "cart"

type CartModel struct {
	common.SQLModel `json:",inline"`
	UserID          int                  `json:"user_id" gorm:"column:user_id"`
	ItemID          int                  `json:"item_id" gorm:"column:item_id"`
	Quantity        int                  `json:"quantity" gorm:"column:quantity"`
	Item            *itemmodel.ItemModel `json:"item" gorm:"foreignKey:item_id,references:id"`
}

func (CartModel) TableName() string {
	return "cart"
}
