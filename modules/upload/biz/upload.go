package uploadbiz

import (
	"context"
	"demo/common"
	"demo/components/uploadprovider"
)

type UploadBiz struct {
	provider uploadprovider.UploadProvider
}

func NewUploadBiz(provider uploadprovider.UploadProvider) *UploadBiz {
	return &UploadBiz{provider: provider}
}

func (s *UploadBiz) Upload(ctx context.Context, data []byte, fileName string) (*common.Image, error) {
	return s.provider.SaveFileUploaded(ctx, data, "/image/"+fileName)
}
