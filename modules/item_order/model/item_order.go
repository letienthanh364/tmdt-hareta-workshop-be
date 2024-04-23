package itemordermodel

import (
	"gorm.io/gorm"
	"hareta/appCommon"
	itemmodel "hareta/modules/item/model"
	ordermodel "hareta/modules/order/model"
)

const EntityName = "ItemOrder"

type ItemOrder struct {
	appCommon.SQLModel
	ItemId     int64             `json:"-" gorm:"column:item_id"`
	OrderId    int64             `json:"-" gorm:"column:order_id"`
	Quantity   int64             `json:"quantity" gorm:"column:quantity"`
	Item       *itemmodel.Item   `json:"item"`
	Order      *ordermodel.Order `json:"-"`
	gorm.Index `gorm:"uniqueIndex:idx_item_order;column:item_id,order_id"`
}

func (ItemOrder) TableName() string {
	return "item_order"
}

func (s *ItemOrder) Mask(isAdmin bool) {
	s.GenUID(appCommon.DbTypeItemOrder)
}

type ItemOrderList struct {
	OrderId string `form:"order_id" json:"order_id" binding:"required"`
}
