package eventstorage

import (
	"context"
	"hareta/appCommon"
	eventmodel "hareta/modules/event/model"
)

func (s *sqlStore) UpdateEvent(ctx context.Context, id int64, data *eventmodel.EventUpdate) error {
	db := s.db.Table(eventmodel.Event{}.TableName())
	conditions := make(map[string]interface{})
	conditions["id"] = id

	updateData := make(map[string]interface{})
	if data.DateStart != nil {
		updateData["date_start"] = data.DateStart
	}
	if data.DateEnd != nil {
		updateData["date_end"] = data.DateEnd
	}
	if data.OverallContent != nil {
		updateData["overall_content"] = data.OverallContent
	}
	if data.DetailContent != nil {
		updateData["detail_content"] = data.DetailContent
	}
	if data.Discount != nil {
		updateData["discount"] = data.Discount
	}

	if err := db.Where(conditions).Updates(updateData).Error; err != nil {
		return appCommon.ErrDB(err)
	}
	return nil
}
