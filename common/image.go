package common

import (
	"database/sql/driver"
	"errors"
	"github.com/goccy/go-json"
)

type Image struct {
	URL       string `json:"url" binding:"required"`
	Width     int    `json:"width" binding:"required"`
	Height    int    `json:"height" binding:"required"`
	CloudName string `json:"cloud_name"`
	Extension string `json:"extension"`
}

func (j *Image) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("Failed to unmarshall json images")
	}
	var img Image
	if err := json.Unmarshal(bytes, &img); err != nil {
		return err
	}
	*j = img
	return nil
}

func (j *Image) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

type Images []Image

func (j *Images) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("Failed to unmarshall json images")
	}
	var img Images
	if err := json.Unmarshal(bytes, &img); err != nil {
		return err
	}
	*j = img
	return nil
}

func (j *Images) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

var (
	ErrCannotFindImage = NewCustomError(errors.New("Cannot find the image"), "Cannot find the image", "ErrCannotFindImage")
)
