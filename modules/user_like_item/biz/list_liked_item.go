package userlikeitembiz

import (
	"context"
	"demo/common"
	itemmodel "demo/modules/item/model"
	usermodel "demo/modules/user/model"
	userlikeitemmodel "demo/modules/user_like_item/model"
)

type listLikedItemStore interface {
	List(ctx context.Context, paging *common.Paging, conditions map[string]interface{}, moreInfo ...string) ([]userlikeitemmodel.UserLikeItem, error)
}

type listLikedItemBiz struct {
	store listLikedItemStore
}

func NewListLikedItemBiz(store listLikedItemStore) *listLikedItemBiz {
	return &listLikedItemBiz{store: store}
}

func (biz *listLikedItemBiz) ListLikedItem(ctx context.Context, user *usermodel.User, paging *common.Paging) ([]itemmodel.Item, error) {
	if paging == nil {
		paging = &common.Paging{
			Page:  1,
			Limit: 50,
		}
	}
	res, err := biz.store.List(ctx, paging, map[string]interface{}{"user_id": user.Id}, "Item")
	if err != nil {
		return nil, common.ErrCannotListEntity(userlikeitemmodel.EntityName, err)
	}

	ans := make([]itemmodel.Item, len(res))
	for i := range res {
		ans[i] = *res[i].Item
		ans[i].Mask(false)
	}
	if len(ans) > 0 {
		paging.NextCursor = ans[len(ans)-1].FakeId.String()
	}
	return ans, nil
}
