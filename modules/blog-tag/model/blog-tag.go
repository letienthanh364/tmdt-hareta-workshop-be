package blogtagmodel

const EntityName = "BlogTag"

type BlogTag struct {
	BlogId int64  `json:"blog_id" gorm:"column:blog_id;primaryKey"`
	Tag    string `json:"tag_id" gorm:"type:varchar(255);column:tag_id;primaryKey"`
}

func (BlogTag) TableName() string {
	return "blog_tag"
}
