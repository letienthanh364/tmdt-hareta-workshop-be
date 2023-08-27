package userlikeitembiz

import (
	"context"
	"hareta/appCommon"
	itemmodel "hareta/modules/item/model"
	usermodel "hareta/modules/user/model"
	userlikeitemmodel "hareta/modules/user_like_item/model"
)

type listLikedItemStore interface {
	List(ctx context.Context, paging *appCommon.Paging, conditions map[string]interface{}, moreInfo ...string) ([]userlikeitemmodel.UserLikeItem, error)
}

type listLikedItemBiz struct {
	store listLikedItemStore
}

func NewListLikedItemBiz(store listLikedItemStore) *listLikedItemBiz {
	return &listLikedItemBiz{store: store}
}

func (biz *listLikedItemBiz) ListLikedItem(ctx context.Context, user *usermodel.User, paging *appCommon.Paging) ([]itemmodel.Item, error) {
	if paging == nil {
		paging = &appCommon.Paging{
			Page:  1,
			Limit: 50,
		}
	}
	res, err := biz.store.List(ctx, paging, map[string]interface{}{"user_id": user.Id}, "Item", "Item.Avatar")
	if err != nil {
		return nil, appCommon.ErrCannotListEntity(userlikeitemmodel.EntityName, err)
	}

	ans := make([]itemmodel.Item, 0)
	for i := range res {
		if res[i].Item.Status == itemmodel.StatusDeleted {
			continue
		}
		ans = append(ans, *res[i].Item)
		ans[len(ans)-1].Mask(false)
		if ans[len(ans)-1].Avatar != nil {
			ans[len(ans)-1].Avatar.Mask(false)
		}
	}
	if len(ans) > 0 {
		paging.NextCursor = ans[len(ans)-1].FakeId.String()
	}
	return ans, nil
}
