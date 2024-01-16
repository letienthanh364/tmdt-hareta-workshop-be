package eventitemmodel

import itemmodel "hareta/modules/item/model"

type EventItem struct {
	EventId int64           `json:"-" gorm:"column:event_id"`
	ItemId  int64           `json:"-" gorm:"column:item_id"`
	Item    *itemmodel.Item `json:"item" gorm:"references:ItemId;foreignKey:Id"`
}

func (EventItem) TableName() string {
	return "event_item"
}

type EventItemCreate struct {
	EventId int64 `json:"event_id" binding:"required"`
	ItemId  int64 `json:"item_id" binding:"required"`
}
