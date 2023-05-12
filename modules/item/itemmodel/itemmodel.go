package itemmodel

import "demo/common"

const EntityName = "item"

type ItemModel struct {
	common.SQLModel `json:",inline"`
	Name            string         `json:"name" gorm:"column:name" binding:"required"`
	Price           int            `json:"price" gorm:"column:price" binding:"required"`
	Signature       bool           `json:"signature" gorm:"column:signature"`
	LikeCount       int            `json:"like_count" gorm:"column:like_count"`
	Images          *common.Images `json:"images" gorm:"column:images"`
	Description     string         `json:"description" gorm:"column:description"`
	Collection      string         `json:"collection" gorm:"column:collection"`
	Quantity        int            `json:"quantity" gorm:"column:quantity;default:0"`
	SoldQuantity    int            `json:"sold_quantity" gorm:"column:sold_quantity"`
	Event           int            `json:"event" gorm:"column:event"`
	Type            string         `json:"type" gorm:"column:type"`
	ProductLine     string         `json:"product_line" gorm:"column:product_line"`
	Code            string         `json:"code" gorm:"column:code"`
	Logo            *common.Image  `json:"logo" gorm:"column:logo"`
}

func (u *ItemModel) Mask() {
	u.GenUID(common.DbTypeItem)
}
func (ItemModel) TableName() string {
	return "item"
}
