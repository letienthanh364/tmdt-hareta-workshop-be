package paymentbiz

import (
	"context"
	"errors"

	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/appCommon"
	itemordermodel "hareta/modules/item_order/model"
	ordermodel "hareta/modules/order/model"
	paymentmodel "hareta/modules/payment/model"
	"hareta/plugin/stripe"
)

type orderFindStore interface {
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*ordermodel.Order, error)
}

type orderUpdateStore interface {
	UpdateWithCondition(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}

type itemOrderListStore interface {
	List(ctx context.Context, paging *appCommon.Paging, conditions map[string]interface{}, moreInfo ...string) ([]itemordermodel.ItemOrder, error)
}

type createCheckoutBiz struct {
	orderStore     orderFindStore
	orderUpdate    orderUpdateStore
	itemOrderStore itemOrderListStore
	stripePlugin   *stripe.StripePlugin
	logger         logger.Logger
}

func NewCreateCheckoutBiz(
	orderStore orderFindStore,
	orderUpdate orderUpdateStore,
	itemOrderStore itemOrderListStore,
	stripePlugin *stripe.StripePlugin,
) *createCheckoutBiz {
	return &createCheckoutBiz{
		orderStore:     orderStore,
		orderUpdate:    orderUpdate,
		itemOrderStore: itemOrderStore,
		stripePlugin:   stripePlugin,
		logger:         logger.GetCurrent().GetLogger("PaymentCreateCheckoutBiz"),
	}
}

var (
	ErrOrderAlreadyPaid = appCommon.NewCustomError(
		errors.New("order already paid"),
		"Order has already been paid",
		"ErrOrderAlreadyPaid",
	)
	ErrOrderNotFound = appCommon.NewCustomError(
		errors.New("order not found"),
		"Order not found",
		"ErrOrderNotFound",
	)
)

func (biz *createCheckoutBiz) CreateCheckout(ctx context.Context, req *paymentmodel.CheckoutRequest) (*paymentmodel.CheckoutResponse, error) {
	orderId, err := appCommon.FromBase58(req.OrderId)
	if err != nil {
		return nil, appCommon.ErrInvalidRequest(err)
	}

	order, err := biz.orderStore.FindDataWithCondition(ctx, map[string]interface{}{
		"id": orderId.GetLocalID(),
	})
	if err != nil {
		if err == appCommon.RecordNotFound {
			return nil, ErrOrderNotFound
		}
		biz.logger.WithSrc().Errorln(err)
		return nil, appCommon.ErrCannotGetEntity(ordermodel.EntityName, err)
	}

	if order.PaymentStatus == ordermodel.PaymentStatusPaid {
		return nil, ErrOrderAlreadyPaid
	}

	// If session already exists, return it (idempotency).
	if order.StripeSessionId != "" {
		sess, err := biz.stripePlugin.GetCheckoutSession(order.StripeSessionId)
		if err == nil && sess.URL != "" {
			return &paymentmodel.CheckoutResponse{
				CheckoutURL: sess.URL,
				SessionId:   sess.ID,
			}, nil
		}
	}

	paging := &appCommon.Paging{Page: 1, Limit: 100}
	itemOrders, err := biz.itemOrderStore.List(ctx, paging, map[string]interface{}{
		"order_id": orderId.GetLocalID(),
	}, "Item")
	if err != nil {
		biz.logger.WithSrc().Errorln(err)
		return nil, appCommon.ErrCannotListEntity(itemordermodel.EntityName, err)
	}

	items := make([]stripe.CheckoutItem, len(itemOrders))
	for i, io := range itemOrders {
		items[i] = stripe.CheckoutItem{
			Name:     io.Item.Name,
			Quantity: io.Quantity,
			Price:    io.Item.Price,
		}
	}

	sess, err := biz.stripePlugin.CreateCheckoutSession(req.OrderId, order.Email, items)
	if err != nil {
		biz.logger.WithSrc().Errorln(err)
		return nil, appCommon.ErrInternal(err)
	}

	if err := biz.orderUpdate.UpdateWithCondition(ctx, map[string]interface{}{
		"id": orderId.GetLocalID(),
	}, map[string]interface{}{
		"stripe_session_id": sess.ID,
	}); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return nil, appCommon.ErrCannotUpdateEntity(ordermodel.EntityName, err)
	}

	return &paymentmodel.CheckoutResponse{
		CheckoutURL: sess.URL,
		SessionId:   sess.ID,
	}, nil
}
