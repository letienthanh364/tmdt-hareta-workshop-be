package itemlikemodel

import (
	"demo/common"
	"demo/modules/item/itemmodel"
	"errors"
	"time"
)

const EntityName = "item_like"

type ItemLikeModel struct {
	ItemID    int                  `json:"item_id" gorm:"item_id"`
	UserID    int                  `json:"user_id" gorm:"user_id"`
	Status    bool                 `json:"status" gorm:"status;default:1;"`
	CreatedAt *time.Time           `json:"created_at,omitempty" gorm:"created_at"`
	UpdatedAt *time.Time           `json:"updated_at,omitempty" gorm:"updated_at"`
	Item      *itemmodel.ItemModel `gorm:"references:ItemID;foreignKey:Id"`
}

func (ItemLikeModel) TableName() string {
	return "item_like"
}

var (
	ErrUserLikedItem = common.NewCustomError(errors.New("User has liked this item"),
		"User has liked this item", "ErrUserLikedItem")
	ErrUserDidNotLikeThisItem = common.NewCustomError(
		errors.New("user did not like this item before"),
		"User did not like this item before",
		"ErrUserDidNotLikeThisItem")
)
