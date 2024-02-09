package eventstorage

import (
	"context"
	"fmt"
	"hareta/appCommon"
	eventmodel "hareta/modules/event/model"
	eventitemmodel "hareta/modules/event_item/model"
	"time"
)

func (s *sqlStore) List(ctx context.Context, paging *appCommon.Paging, conditions map[string]interface{}, moreInfo ...string) ([]eventmodel.Event, error) {
	db := s.db.Table(eventmodel.Event{}.TableName()).Where(conditions)
	if err := db.Count(&paging.Total).Error; err != nil {
		return nil, appCommon.ErrDB(err)
	}
	if v := paging.FakeCursor; v != "" {
		if uid, err := appCommon.FromBase58(v); err == nil {
			db = db.Where(fmt.Sprintf("%s.id > ?", eventmodel.Event{}.TableName()), uid.GetLocalID())
		}
	} else {
		db = db.Offset((paging.Page - 1) * paging.Limit)
	}
	var result []struct {
		appCommon.SQLModel
		DateStart      time.Time                 `json:"date_start" gorm:"column:date_start"`
		DateEnd        time.Time                 `json:"date_end" gorm:"column:date_end"`
		OverallContent string                    `json:"overall_content" gorm:"column:overall_content"`
		DetailContent  string                    `json:"detail_content" gorm:"column:detail_content"`
		Discount       int64                     `json:"discount" gorm:"column:discount"`
		Avatar         string                    `json:"avatar" gorm:"column:avatar"`
		Items          *eventitemmodel.EventItem `json:"items" gorm:"foreignKey:EventId;references:Id"`
	}
	for i := range moreInfo {
		db = db.Joins(moreInfo[i])
	}
	if err := db.
		Limit(paging.Limit).
		Find(&result).Error; err != nil {
		return nil, appCommon.ErrDB(err)
	}
	return nil, nil
}
