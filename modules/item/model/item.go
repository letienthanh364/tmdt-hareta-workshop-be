package itemmodel

import "demo/common"

const EntityName = "Item"

type Item struct {
	common.SQLModel `json:",inline"`
	Name            string `json:"name" gorm:"column:name"`
	Quantity        int64  `json:"quantity" gorm:"column:name"`
	Description     string `json:"description" gorm:"column:description"`
	Collection      string `json:"collection" gorm:"column:collection"`
}

type ItemCreate struct {
	Name        string `json:"name" binding:"required"`
	Quantity    int64  `json:"quantity" binding:"required"`
	Description string `json:"description" binding:"required"`
	Collection  string `json:"collection" binding:"required"`
}

func (Item) TableName() string {
	return "item"
}

func (s *Item) Mask(isAdmin bool) {
	s.GenUID(common.DbTypeItem)
}
