package ordermodel

import (
	"database/sql/driver"
	"demo/common"
	"encoding/json"
	"errors"
)

const (
	DELETED = iota
	PENDING
	DELIVERED
	RECEIVED
	REJECTED
)

const EntityName = "order"

type arr []int

func (j *arr) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("Failed to unmarshall json array items")
	}
	var data arr
	if err := json.Unmarshal(bytes, &data); err != nil {
		return err
	}
	*j = data
	return nil
}
func (j *arr) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

type OrderModel struct {
	common.SQLModel `json:",inline"`
	Item            *common.SimpleItems `json:"item" gorm:"column:item_id"`
	UserID          int                 `json:"user_id" gorm:"column:user_id"`
	Address         string              `json:"address" gorm:"column:address"`
	Phone           string              `json:"phone" gorm:"column:phone"`
	Email           string              `json:"email" gorm:"column:email"`
}

func (s *OrderModel) Mask() {
	s.GenUID(common.DbTypeUser)
}

func (OrderModel) TableName() string {
	return "order"
}
