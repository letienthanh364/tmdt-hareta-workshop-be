package itemimagebiz

import (
	"context"
	"fmt"
	"github.com/leductoan3082004/go-sdk/plugin/aws"
	"hareta/common"
	"hareta/components/asyncjob"
	imagemodel "hareta/modules/image/model"
	itemmodel "hareta/modules/item/model"
	itemimagemodel "hareta/modules/item_image/model"
	"path/filepath"
	"time"
)

type addStore interface {
	CreateMany(ctx context.Context, data []*itemimagemodel.ItemImage) error
}
type addImageStore interface {
	CreateMany(ctx context.Context, data []*imagemodel.Image) error
}
type addItemStore interface {
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*itemmodel.Item, error)
}
type addBiz struct {
	store     addStore
	imgStore  addImageStore
	s3        aws.S3
	itemStore addItemStore
}

func NewAddBiz(store addStore, imgStore addImageStore, s3 aws.S3, itemStore addItemStore) *addBiz {
	return &addBiz{store: store, s3: s3, imgStore: imgStore, itemStore: itemStore}
}
func (biz *addBiz) Add(ctx context.Context, data [][]byte, fileName []string, fakeId string) ([]*itemimagemodel.ItemImage, error) {

	id, err := common.FromBase58(fakeId)
	if err != nil {
		return nil, common.ErrInvalidRequest(err)
	}
	_, err = biz.itemStore.FindDataWithCondition(ctx, map[string]interface{}{
		"id": id.GetLocalID(),
	})
	if err != nil {
		if err == common.RecordNotFound {
			return nil, common.ErrEntityNotFound(itemmodel.EntityName, err)
		}
		return nil, common.ErrCannotGetEntity(itemmodel.EntityName, err)
	}
	imageCreate := make([]*imagemodel.Image, len(fileName))
	job := func(data []byte, index int) func(ctx context.Context) error {
		return func(ctx context.Context) error {
			fileExt := filepath.Ext(fileName[index]) // "img.jpg" => ".jpg"
			if fileExt != ".png" && fileExt != ".jpg" && fileExt != ".jpeg" {
				return imagemodel.ErrInvalidImageFormat
			}
			fileName := fmt.Sprintf("%d%d%s", time.Now().Nanosecond(), index, fileExt) // 9129324893248.jpg
			_, err := biz.s3.UploadFileData(ctx, data, "image/"+fileName)

			if err != nil {
				return err
			}
			createData := imagemodel.Image{
				URL:      "https://d2csq352pki9k7.cloudfront.net/image/" + fileName,
				FileName: fileName,
			}
			imageCreate[index] = &createData
			return nil
		}
	}

	jobHdl := make([]asyncjob.Job, len(fileName))
	for i := 0; i < len(jobHdl); i++ {
		jobHdl[i] = asyncjob.NewJob(job(data[i], i))
	}
	hdl := asyncjob.NewGroup(true, jobHdl...)
	if err := hdl.Run(ctx); err != nil {
		return nil, common.ErrInternal(err)
	}

	if err := biz.imgStore.CreateMany(ctx, imageCreate); err != nil {
		return nil, common.ErrCannotCreateEntity(imagemodel.EntityName, err)
	}
	dataCreate := make([]*itemimagemodel.ItemImage, len(fileName))
	for i := range imageCreate {
		fmt.Println(*imageCreate[i], id.GetLocalID())
		dataCreate[i] = &itemimagemodel.ItemImage{
			ItemId:  int64(id.GetLocalID()),
			ImageId: imageCreate[i].Id,
		}
	}
	if err := biz.store.CreateMany(ctx, dataCreate); err != nil {
		return nil, common.ErrCannotCreateEntity(itemimagemodel.EntityName, err)
	}
	for i := range dataCreate {
		dataCreate[i].Mask(false)
	}
	return dataCreate, nil
}
