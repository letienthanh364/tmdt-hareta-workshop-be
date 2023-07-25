package itemimagebiz

import (
	"context"
	"hareta/common"
	imagemodel "hareta/modules/image/model"
	itemimagemodel "hareta/modules/item_image/model"
)

type listStore interface {
	List(ctx context.Context, paging *common.Paging, conditions map[string]interface{}, moreInfo ...string) ([]itemimagemodel.ItemImage, error)
}
type listBiz struct {
	store listStore
}

func NewListBiz(store listStore) *listBiz {
	return &listBiz{store: store}
}
func (biz *listBiz) List(ctx context.Context, data *itemimagemodel.ItemList) ([]imagemodel.Image, error) {
	data.Paging.Fulfill()
	id, err := common.FromBase58(data.Id)
	if err != nil {
		return nil, common.ErrInvalidRequest(err)
	}
	res, err := biz.store.List(ctx, &data.Paging, map[string]interface{}{"item_id": id.GetLocalID()}, "Image")

	ans := make([]imagemodel.Image, len(res))
	for i := range res {
		ans[i] = *res[i].Image
		ans[i].Mask(false)
	}
	if len(ans) > 0 {
		data.NextCursor = ans[len(ans)-1].FakeId.String()
	}
	return ans, nil
}
