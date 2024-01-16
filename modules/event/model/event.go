package eventmodel

import (
	"hareta/appCommon"
	"time"
)

const EntityName = "Event"

type Event struct {
	appCommon.SQLModel
	DateStart      time.Time `json:"date_start" gorm:"column:date_start"`
	DateEnd        time.Time `json:"date_end" gorm:"column:date_end"`
	OverallContent string    `json:"overall_content" gorm:"column:overall_content"`
	DetailContent  string    `json:"detail_content" gorm:"column:detail_content"`
	Discount       int64     `json:"discount" gorm:"column:discount"`
	Avatar         string    `json:"avatar" gorm:"column:avatar"`
}

func (Event) TableName() string {
	return "event"
}

type EventCreate struct {
	DateStart      time.Time `json:"date_start" binding:"required"`
	DateEnd        time.Time `json:"date_end" binding:"required"`
	OverallContent string    `json:"overall_content"`
	DetailContent  string    `json:"detail_content"`
	Discount       int64     `json:"discount"`
}

type EventUpdate struct {
	Id             string     `json:"id" binding:"required"`
	DateStart      *time.Time `json:"date_start"`
	DateEnd        *time.Time `json:"date_end"`
	OverallContent *string    `json:"overall_content"`
	DetailContent  *string    `json:"detail_content"`
	Discount       *int64     `json:"discount"`
}
