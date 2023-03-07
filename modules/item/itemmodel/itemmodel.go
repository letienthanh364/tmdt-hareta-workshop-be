package itemmodel

import "demo/common"

const EntityName = "item"

type ItemModel struct {
	common.SQLModel `json:",inline"`
	Name            string `json:"name" gorm:"column:name"`
	Price           int    `json:"price" gorm:"column:price"`
	Signature       string `json:"signature" gorm:"column:signature"`
	LikeCount       int    `json:"like_count" gorm:"column:like_count"`
	Avatar          string `json:"avatar,omitempty" gorm:"column:avatar"`
}

func (ItemModel) TableName() string {
	return "item"
}
