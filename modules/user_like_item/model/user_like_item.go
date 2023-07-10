package userlikeitemmodel

import (
	"errors"
	"hareta/common"
	itemmodel "hareta/modules/item/model"
	usermodel "hareta/modules/user/model"
)

const EntityName = "UserLikeItem"

type UserLikeItem struct {
	common.SQLModel `json:",inline"`
	UserId          int64           `json:"user_id" gorm:"column:user_id"`
	ItemId          int64           `json:"item_id" gorm:"column:item_id"`
	User            *usermodel.User `json:"user" gorm:"references:UserId;foreignKey:Id;"`
	Item            *itemmodel.Item `json:"item" gorm:"references:ItemId;foreignKey:Id;"`
}

func (UserLikeItem) TableName() string {
	return "user_like_item"
}

type UserLikeItemCreate struct {
	ItemId string `json:"item_id" binding:"required"`
}
type UserLikeItemDelete struct {
	ItemId string `json:"item_id" binding:"required"`
}

var (
	ErrUserHasLikedItem = common.NewCustomError(
		errors.New("user has liked this item"),
		"User has liked this item",
		"ErrUserHasLikedItem",
	)
	ErrUserHasNotLikedItem = common.NewCustomError(
		errors.New("user has not liked this item"),
		"User has not liked this item",
		"ErrUserHasNotLikedItem",
	)
)
