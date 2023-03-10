package ipmodel

import "time"

type IpModel struct {
	IP           string     `json:"ip" gorm:"column:ip"`
	RequestCount int        `json:"request_count" gorm:"column:request_count"`
	CreatedAt    *time.Time `json:"-" gorm:"column:created_at"`
	UpdatedAt    *time.Time `json:"-" gorm:"column:updated_at"`
}

func (IpModel) TableName() string {
	return "ip"
}
