package itemmodel

import "demo/common"

const EntityName = "item"

type ItemModel struct {
	common.SQLModel `json:",inline"`
	Name            string `json:"name" gorm:"column:name"`
	Price           int    `json:"price" gorm:"column:price"`
	Signature       string `json:"signature" gorm:"column:signature"`
	LikeCount       int    `json:"like_count" gorm:"column:like_count"`
	Avatar          string `json:"avatar" gorm:"column:avatar"`
	Description     string `json:"description" gorm:"column:description"`
	Collection      string `json:"collection" gorm:"column:collection"`
}

func (ItemModel) TableName() string {
	return "item"
}
