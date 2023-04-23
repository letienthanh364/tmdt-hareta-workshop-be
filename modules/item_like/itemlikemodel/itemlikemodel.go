package itemlikemodel

import (
	"demo/modules/item/itemmodel"
	"time"
)

const EntityName = "item_like"

type ItemLikeModel struct {
	ItemID    int                  `json:"item_id" gorm:"item_id"`
	UserID    int                  `json:"user_id" gorm:"user_id"`
	CreatedAt *time.Time           `json:"created_at,omitempty" gorm:"created_at"`
	UpdatedAt *time.Time           `json:"updated_at,omitempty" gorm:"updated_at"`
	Item      *itemmodel.ItemModel `gorm:"references:ItemID;foreignKey:Id"`
}

func (ItemLikeModel) TableName() string {
	return "item_like"
}
