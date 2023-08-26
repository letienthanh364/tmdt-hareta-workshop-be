package itemordermodel

import (
	"hareta/appCommon"
	itemmodel "hareta/modules/item/model"
	ordermodel "hareta/modules/order/model"
)

const EntityName = "ItemOrder"

type ItemOrder struct {
	appCommon.SQLModel
	ItemId   int64             `json:"-" gorm:"column:item_id"`
	OrderId  int64             `json:"-" gorm:"column:order_id"`
	Quantity int64             `json:"quantity" gorm:"column:quantity"`
	Item     *itemmodel.Item   `json:"item"`
	Order    *ordermodel.Order `json:"-"`
}

func (ItemOrder) TableName() string {
	return "item_order"
}
