package cartbiz

import (
	"context"
	"demo/common"
	cartmodel "demo/modules/cart/model"
	itemmodel "demo/modules/item/model"
	usermodel "demo/modules/user/model"
)

type createStore interface {
	Create(ctx context.Context, data *cartmodel.Cart) error
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*cartmodel.Cart, error)
	UpdateWithCondition(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}
type itemCreateStore interface {
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*itemmodel.Item, error)
}
type createBiz struct {
	store     createStore
	itemStore itemCreateStore
}

func NewCreateBiz(store createStore, store2 itemCreateStore) *createBiz {
	return &createBiz{store: store, itemStore: store2}
}
func (biz *createBiz) Create(ctx context.Context, user *usermodel.User, data *cartmodel.CartCreate) (*cartmodel.Cart, error) {
	itemId, err := common.FromBase58(data.ItemId)
	if err != nil {
		return nil, common.ErrInvalidRequest(err)
	}

	res, err := biz.store.FindDataWithCondition(ctx, map[string]interface{}{
		"user_id": user.Id,
		"item_id": itemId.GetLocalID(),
	})

	if err != nil {
		if err != common.RecordNotFound {
			return nil, common.ErrCannotGetEntity(cartmodel.EntityName, err)
		}
	}

	item, err := biz.itemStore.FindDataWithCondition(ctx, map[string]interface{}{"id": itemId.GetLocalID()})

	if res == nil {
		if item.Quantity < data.Quantity {
			return nil, cartmodel.ErrQuantityExceed
		}
		createData := cartmodel.Cart{
			UserId:   user.Id,
			ItemId:   int64(itemId.GetLocalID()),
			Quantity: data.Quantity,
		}
		if err := biz.store.Create(ctx, &createData); err != nil {
			return nil, common.ErrCannotCreateEntity(cartmodel.EntityName, err)
		}
	} else {
		if item.Quantity < data.Quantity+res.Quantity {
			return nil, cartmodel.ErrQuantityExceed
		}
		if err := biz.store.UpdateWithCondition(ctx, map[string]interface{}{
			"id": res.Id,
		}, map[string]interface{}{
			"quantity": res.Quantity + data.Quantity,
		}); err != nil {
			return nil, common.ErrCannotUpdateEntity(cartmodel.EntityName, err)
		}
	}
	return nil, nil
}
