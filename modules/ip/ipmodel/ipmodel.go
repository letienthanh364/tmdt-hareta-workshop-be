package ipmodel

import "demo/common"

const EntityName = "ip"

type IP struct {
	common.SQLModel `json:",inline"`
	IP              string `json:"ip" gorm:"ip"`
}

func (IP) TableName() string {
	return "ip"
}
