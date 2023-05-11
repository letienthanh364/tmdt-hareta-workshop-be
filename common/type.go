package common

import (
	"database/sql/driver"
	"demo/modules/item/itemmodel"
	"encoding/json"
	"errors"
)

type SimpleItemModel struct {
	Id       int                  `json:"id"`
	Quantity int                  `json:"quantity"`
	Item     *itemmodel.ItemModel `json:"item" gorm:"foreignKey:id;references:id"`
}

func (j *SimpleItemModel) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("Failed to unmarshall json items")
	}
	var item SimpleItemModel
	if err := json.Unmarshal(bytes, &item); err != nil {
		return err
	}
	*j = item
	return nil
}

func (j *SimpleItemModel) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}
