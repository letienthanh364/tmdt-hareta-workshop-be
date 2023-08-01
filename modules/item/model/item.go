package itemmodel

import (
	"github.com/mitchellh/mapstructure"
	"hareta/common"
	imagemodel "hareta/modules/image/model"
	"math"
)

const EntityName = "Item"
const (
	StatusActive = iota
	StatusDeleted
	StatusOutOfStock
)

type Item struct {
	common.SQLModel `json:",inline"`
	Name            string            `json:"name" gorm:"column:name"`
	Category        string            `json:"category" gorm:"column:category"`
	Quantity        int64             `json:"quantity" gorm:"column:quantity"`
	Discount        int64             `json:"discount" gorm:"column:discount"`
	Description     string            `json:"description" gorm:"column:description"`
	Collection      string            `json:"collection" gorm:"column:collection"`
	Type            string            `json:"type" gorm:"column:type"`
	Price           int64             `json:"price" gorm:"column:price"`
	LikeCount       int64             `json:"like_count" gorm:"column:like_count"`
	ProductLine     string            `json:"product_line" gorm:"column:product_line"`
	AvatarId        int64             `json:"-" gorm:"column:avatar_id"`
	Avatar          *imagemodel.Image `json:"avatar" column:"references:AvatarId;foreignKey:Id"`
}

const ItemTypeName = "ItemType"

var Type = []string{"category", "collection", "type", "product_line"}

type ItemListType struct {
	Name string `json:"name" binding:"required" form:"name"`
}

func (s *PriceFilter) FulFill() {
	if s.LowerPrice == nil {
		s.LowerPrice = new(int64)
		*s.LowerPrice = 0
	}
	if s.UpperPrice == nil {
		s.UpperPrice = new(int64)
		*s.UpperPrice = math.MaxInt64
	}
}
func (Item) TableName() string {
	return "item"
}
func (ItemUpdate) TableName() string {
	return "item"
}

func (s *Item) Mask(isAdmin bool) {
	s.GenUID(common.DbTypeItem)
}
func (s *SimpleItem) Mask(isAdmin bool) {
	s.GenUID(common.DbTypeItem)
}

type SimpleItem struct {
	common.SQLModel `json:",inline"`
	Name            string            `json:"name" gorm:"column:name"`
	Category        string            `json:"category" gorm:"column:category"`
	Discount        int64             `json:"discount" gorm:"column:discount"`
	Collection      string            `json:"collection" gorm:"column:collection"`
	Type            string            `json:"type" gorm:"column:type"`
	Price           int64             `json:"price" gorm:"column:price"`
	LikeCount       int64             `json:"like_count" gorm:"column:like_count"`
	ProductLine     string            `json:"product_line" gorm:"column:product_line"`
	Quantity        int64             `json:"quantity" gorm:"column:quantity"`
	AvatarId        int64             `json:"-" gorm:"column:avatar_id"`
	Avatar          *imagemodel.Image `json:"avatar" column:"references:AvatarId;foreignKey:Id"`
}

type ItemCreate struct {
	Name        string `json:"name" binding:"required"`
	Category    string `json:"category" binding:"required"`
	Discount    int64  `json:"discount,omitempty"`
	Quantity    int64  `json:"quantity" binding:"required"`
	Description string `json:"description" binding:"required"`
	Collection  string `json:"collection" binding:"required"`
	Type        string `json:"type" binding:"required"`
	Price       int64  `json:"price" binding:"required"`
	ProductLine string `json:"product_line" binding:"required"`
}
type PriceFilter struct {
	LowerPrice *int64 `json:"lower_price" form:"lower_price"`
	UpperPrice *int64 `json:"upper_price" form:"upper_price"`
	Desc       *bool  `json:"desc" form:"desc"`
}
type TypeFilter struct {
	Category    *string `json:"category" form:"category"`
	Collection  *string `json:"collection" form:"collection"`
	Type        *string `json:"type" form:"type"`
	ProductLine *string `json:"product_line" form:"product_line"`
}
type SearchFilter struct {
	Name *string `json:"name" form:"name"`
}
type ItemList struct {
	PriceFilter
	TypeFilter
	SearchFilter
}

type ItemUpdateAttr struct {
	Status      *int    `json:"status" mapstructure:"status,omitempty"`
	Name        *string `json:"name" mapstructure:"name,omitempty"`
	Category    *string `json:"category" mapstructure:"category,omitempty"`
	Quantity    *int64  `json:"quantity" mapstructure:"quantity,omitempty"`
	Description *string `json:"description" mapstructure:"description,omitempty"`
	Collection  *string `json:"collection" mapstructure:"collection,omitempty"`
	Type        *string `json:"type" mapstructure:"type,omitempty"`
	Price       *int64  `json:"price" mapstructure:"price,omitempty"`
	ProductLine *string `json:"product_line" mapstructure:"product_line,omitempty"`
	Discount    *int64  `json:"discount" mapstructure:"discount,omitempty"`
}

func (s *ItemUpdateAttr) ToMap() (map[string]interface{}, error) {
	mData := make(map[string]interface{})
	if err := mapstructure.Decode(s, &mData); err != nil {
		return nil, common.ErrInternal(err)
	}
	var deleteKeys []string
	for key, item := range mData {
		if item == nil {
			deleteKeys = append(deleteKeys, key)
		}
	}
	for i := range deleteKeys {
		delete(mData, deleteKeys[i])
	}
	return mData, nil
}

type ItemUpdate struct {
	Id string `json:"id" gorm:"-" binding:"required"`
	ItemUpdateAttr
	AvatarId     int64   `json:"-" gorm:"avatar_id"`
	AvatarFakeId *string `json:"avatar_id" gorm:"-"`
}

type ItemAvtUpdate struct {
	Id      string
	ImageId int64
}
type ItemFind struct {
	Id string `json:"id" binding:"required" form:"id"`
}
type ItemDelete struct {
	Id string `json:"id" binding:"required"`
}
