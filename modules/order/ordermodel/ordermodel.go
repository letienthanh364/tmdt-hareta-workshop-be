package ordermodel

import "demo/common"

const (
	DELETED = iota
	PENDING
	DELIVERED
	RECEIVED
	REJECTED
)

const EntityName = "order"

type OrderModel struct {
	common.SQLModel `json:",inline"`
	Item            *common.SimpleItemModel `json:"item" gorm:"column:item"`
	Address         string                  `json:"address" gorm:"column:address"`
	Phone           string                  `json:"phone" gorm:"column:phone"`
	Email           string                  `json:"email" gorm:"column:email"`
}

func (OrderModel) TableName() string {
	return "order"
}
