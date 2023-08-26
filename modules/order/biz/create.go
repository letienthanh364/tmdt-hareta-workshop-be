package orderbiz

import (
	"context"
	"errors"
	"github.com/go-redsync/redsync/v4"
	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/appCommon"
	cartmodel "hareta/modules/cart/model"
	itemmodel "hareta/modules/item/model"
	ordermodel "hareta/modules/order/model"
	usermodel "hareta/modules/user/model"
)

type createStore interface {
	Create(ctx context.Context, data *ordermodel.Order) error
}
type itemStore interface {
	ListInIds(ctx context.Context, ids []int64, moreInfo ...string) ([]itemmodel.Item, error)
}
type cartListStore interface {
	ListInIds(ctx context.Context, ids []int64, moreInfo ...string) ([]cartmodel.Cart, error)
	DeleteInIds(ctx context.Context, ids []int64) error
}
type createBiz struct {
	store     createStore
	itemStore itemStore
	cartStore cartListStore
	logger    logger.Logger
}

func NewCreateBiz(store createStore, cartStore cartListStore, itemStore itemStore) *createBiz {
	return &createBiz{
		itemStore: itemStore,
		store:     store,
		cartStore: cartStore,
		logger:    logger.GetCurrent().GetLogger("OrderCreateBiz"),
	}
}

func (biz *createBiz) Create(ctx context.Context, user *usermodel.User, data *ordermodel.OrderCreate, lock *redsync.Redsync) (*ordermodel.Order, error) {
	locker := lock.NewMutex(appCommon.LockOrder)
	if err := locker.Lock(); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return nil, appCommon.ErrInternal(err)
	}
	defer locker.Unlock()

	cartIds := make([]int64, len(data.Id))
	for i := range cartIds {
		id, err := appCommon.FromBase58(data.Id[i])
		if err != nil {
			return nil, appCommon.ErrInvalidRequest(err)
		}
		cartIds[i] = int64(id.GetLocalID())
	}

	cartItems, err := biz.cartStore.ListInIds(ctx, cartIds, "Item")
	if err != nil {
		biz.logger.WithSrc().Errorln(err)
		return nil, appCommon.ErrCannotListEntity(cartmodel.EntityName, err)
	}

	if cartItems == nil || len(cartItems) != len(data.Id) {
		return nil, appCommon.ErrInvalidRequest(errors.New("len of data ids does not match with system ids"))
	}

	for i := range cartItems {
		if cartItems[i].Quantity > cartItems[i].Item.Quantity {
			return nil, cartmodel.ErrQuantityExceed
		}
	}
	var totalCost int64
	for _, val := range cartItems {
		totalCost += val.Quantity * val.Item.Price
	}

	order := &ordermodel.Order{
		Address: data.Address,
		Name:    data.Name,
		Email:   data.Email,
		Phone:   data.Phone,
		UserId:  user.Id,
		Total:   totalCost,
	}

	if err := biz.cartStore.DeleteInIds(ctx, cartIds); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return nil, appCommon.ErrCannotDeleteEntity(cartmodel.EntityName, err)
	}
	if err := biz.store.Create(ctx, order); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return nil, appCommon.ErrCannotCreateEntity(ordermodel.EntityName, err)
	}
	return order, nil
}
