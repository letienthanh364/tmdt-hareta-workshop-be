package uploadbiz

import (
	"context"
	"github.com/leductoan3082004/go-sdk/plugin/aws"
	"hareta/common"
	imagemodel "hareta/modules/image/model"
	"log"
)

type uploadStore interface {
	Create(ctx context.Context, data *imagemodel.Image) error
}
type uploadBiz struct {
	store    uploadStore
	provider aws.S3
}

func NewUploadBiz(store uploadStore, provider aws.S3) *uploadBiz {
	return &uploadBiz{store: store, provider: provider}
}

func (s *uploadBiz) Upload(ctx context.Context, data []byte, fileName string) (*imagemodel.Image, error) {
	url, err := s.provider.UploadFileData(ctx, data, "image/"+fileName)
	if err != nil {
		log.Print(err)
		return nil, imagemodel.ErrCannotUploadImage
	}
	img := imagemodel.Image{
		URL: url,
	}
	if err := s.store.Create(ctx, &img); err != nil {
		return nil, common.ErrCannotCreateEntity(imagemodel.EntityName, err)
	}
	img.Mask(false)
	return &img, nil
}
