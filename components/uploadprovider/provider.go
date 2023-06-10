package uploadprovider

import (
	"context"
	"demo/modules/image/model"
)

type UploadProvider interface {
	SaveFileUploaded(ctx context.Context, data []byte, dst string) (*imagemodel.Image, error)
}
