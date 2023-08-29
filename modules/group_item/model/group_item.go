package groupitemmodel

import "hareta/appCommon"

const EntityName = "GroupItem"

type GroupItem struct {
	appCommon.SQLModel
	Name string `json:"name" gorm:"column:name"`
}

type GroupCreate struct {
	Name string `json:"name" binding:"required"`
}

func (GroupItem) TableName() string {
	return "group_item"
}
