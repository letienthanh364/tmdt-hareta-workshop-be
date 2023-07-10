package imagemodel

import (
	"errors"
	"github.com/leductoan3082004/go-sdk/appCommon"
	"hareta/common"
)

const EntityName = "image"

type Image struct {
	common.SQLModel `json:",inline"`
	URL             string `json:"url" binding:"required" gorm:"column:url"`
	FileName        string `json:"file_name" gorm:"column:file_name"`
	Width           int    `json:"width" gorm:"column:width"`
	Height          int    `json:"height" gorm:"column:height"`
	CloudName       string `json:"cloud_name" gorm:"column:cloud_name"`
	Extension       string `json:"extension" gorm:"column:extension"`
}

func (Image) TableName() string {
	return "image"
}
func (s *Image) Mask(isAdmin bool) {
	s.GenUID(common.DbTypeImage)
}

type ImageDelete struct {
	Id int64 `json:"id"`
}

var (
	ErrCannotFindImage   = common.NewCustomError(errors.New("Cannot find the image"), "Cannot find the image", "ErrCannotFindImage")
	ErrCannotUploadImage = common.NewCustomError(
		errors.New("Cannot upload the image"),
		"Cannot upload the image",
		"ErrCannotUploadImage",
	)
	ErrInvalidImageFormat = appCommon.NewCustomError(nil, "Invalid image format", "ErrInvalidImageFormat")
)
