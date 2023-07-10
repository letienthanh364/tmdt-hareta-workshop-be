package cartbiz

import (
	"context"
	"errors"
	"hareta/common"
	cartmodel "hareta/modules/cart/model"
	itemmodel "hareta/modules/item/model"
	usermodel "hareta/modules/user/model"
)

type createStore interface {
	Create(ctx context.Context, data *cartmodel.Cart) error
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*cartmodel.Cart, error)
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
	if res != nil {
		return nil, common.ErrEntityExisted(cartmodel.EntityName, errors.New("Cart has existed"))
	}

	item, err := biz.itemStore.FindDataWithCondition(ctx, map[string]interface{}{"id": itemId.GetLocalID()})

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
	createData.Mask(false)
	return &createData, nil
}
