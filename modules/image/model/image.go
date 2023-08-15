package imagemodel

import (
	"errors"
	"hareta/appCommon"
)

const EntityName = "image"

type Image struct {
	appCommon.SQLModel `json:",inline"`
	URL                string `json:"url" binding:"required" gorm:"column:url"`
	FileName           string `json:"file_name" gorm:"column:file_name"`
	Width              int    `json:"width" gorm:"column:width"`
	Height             int    `json:"height" gorm:"column:height"`
	CloudName          string `json:"cloud_name" gorm:"column:cloud_name"`
	Extension          string `json:"extension" gorm:"column:extension"`
}

func (Image) TableName() string {
	return "image"
}
func (s *Image) Mask(isAdmin bool) {
	s.GenUID(appCommon.DbTypeImage)
}

type ImageDelete struct {
	Id int64 `json:"id"`
}

var (
	ErrCannotFindImage   = appCommon.NewCustomError(errors.New("Cannot find the image"), "Cannot find the image", "ErrCannotFindImage")
	ErrCannotUploadImage = appCommon.NewCustomError(
		errors.New("Cannot upload the image"),
		"Cannot upload the image",
		"ErrCannotUploadImage",
	)
	ErrInvalidImageFormat = appCommon.NewCustomError(nil, "Invalid image format", "ErrInvalidImageFormat")
)
