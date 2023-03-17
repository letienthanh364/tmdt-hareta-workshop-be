package cartmodel

import (
	"demo/modules/item/itemmodel"
	"time"
)

const EntityName = "cart"

type CartModel struct {
	ItemID    int                  `json:"item_id" gorm:"column:item_id"`
	UserID    int                  `json:"user_id" gorm:"column:user_id"`
	Quantity  int                  `json:"quantity" gorm:"column:quantity"`
	Status    int                  `json:"status" gorm:"column:status;default:1;"`
	CreatedAt *time.Time           `json:"created_at,omitempty" gorm:"created_at"`
	UpdatedAt *time.Time           `json:"updated_at,omitempty" gorm:"updated_at"`
	Item      *itemmodel.ItemModel `json:"item" gorm:"PRELOAD:false;foreignKey:ItemID;references:Id"`
}

func (CartModel) TableName() string {
	return "cart"
}
