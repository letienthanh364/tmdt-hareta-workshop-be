package uploadbiz

import (
	"context"
	"demo/common"
	"demo/components/uploadprovider"
	imagemodel "demo/modules/image/model"
	"log"
)

type uploadStore interface {
	Create(ctx context.Context, data *imagemodel.Image) error
}
type uploadBiz struct {
	store    uploadStore
	provider uploadprovider.UploadProvider
}

func NewUploadBiz(store uploadStore, provider uploadprovider.UploadProvider) *uploadBiz {
	return &uploadBiz{store: store, provider: provider}
}

func (s *uploadBiz) Upload(ctx context.Context, data []byte, fileName string) (*imagemodel.Image, error) {
	img, err := s.provider.SaveFileUploaded(ctx, data, "image/"+fileName)
	if err != nil {
		log.Print(err)
		return nil, imagemodel.ErrCannotUploadImage
	}
	if err := s.store.Create(ctx, img); err != nil {
		return nil, common.ErrCannotCreateEntity(imagemodel.EntityName, err)
	}
	img.Mask(false)
	return img, nil
}
