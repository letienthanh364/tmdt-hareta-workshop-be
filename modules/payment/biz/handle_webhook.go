package paymentbiz

import (
	"context"
	"encoding/json"

	"github.com/leductoan3082004/go-sdk/logger"
	stripego "github.com/stripe/stripe-go/v76"
	"hareta/appCommon"
	ordermodel "hareta/modules/order/model"
	"hareta/plugin/stripe"
)

type webhookOrderStore interface {
	FindDataWithCondition(ctx context.Context, condition map[string]interface{}, moreInfo ...string) (*ordermodel.Order, error)
	UpdateWithCondition(ctx context.Context, conditions map[string]interface{}, data map[string]interface{}) error
}

type handleWebhookBiz struct {
	orderStore   webhookOrderStore
	stripePlugin *stripe.StripePlugin
	logger       logger.Logger
}

func NewHandleWebhookBiz(
	orderStore webhookOrderStore,
	stripePlugin *stripe.StripePlugin,
) *handleWebhookBiz {
	return &handleWebhookBiz{
		orderStore:   orderStore,
		stripePlugin: stripePlugin,
		logger:       logger.GetCurrent().GetLogger("PaymentHandleWebhookBiz"),
	}
}

func (biz *handleWebhookBiz) HandleWebhook(ctx context.Context, payload []byte, signature string) error {
	event, err := biz.stripePlugin.VerifyWebhookSignature(payload, signature)
	if err != nil {
		biz.logger.WithSrc().Errorln(err)
		return appCommon.ErrInvalidRequest(err)
	}

	switch event.Type {
	case "checkout.session.completed":
		var session stripego.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
			biz.logger.WithSrc().Errorln(err)
			return appCommon.ErrInternal(err)
		}

		if err := biz.handleCheckoutCompleted(ctx, &session); err != nil {
			return err
		}

	case "checkout.session.expired":
		var session stripego.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
			biz.logger.WithSrc().Errorln(err)
			return appCommon.ErrInternal(err)
		}

		if err := biz.handleCheckoutExpired(ctx, &session); err != nil {
			return err
		}
	}

	return nil
}

func (biz *handleWebhookBiz) handleCheckoutCompleted(ctx context.Context, session *stripego.CheckoutSession) error {
	order, err := biz.orderStore.FindDataWithCondition(ctx, map[string]interface{}{
		"stripe_session_id": session.ID,
	})
	if err != nil {
		if err == appCommon.RecordNotFound {
			biz.logger.WithSrc().Warnln("Order not found for session:", session.ID)
			return nil
		}
		biz.logger.WithSrc().Errorln(err)
		return appCommon.ErrCannotGetEntity(ordermodel.EntityName, err)
	}

	// Idempotency check: if already paid, skip.
	if order.PaymentStatus == ordermodel.PaymentStatusPaid {
		return nil
	}

	if err := biz.orderStore.UpdateWithCondition(ctx, map[string]interface{}{
		"id": order.Id,
	}, map[string]interface{}{
		"payment_status": ordermodel.PaymentStatusPaid,
	}); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return appCommon.ErrCannotUpdateEntity(ordermodel.EntityName, err)
	}

	biz.logger.Infoln("Payment completed for order:", order.Id)
	return nil
}

func (biz *handleWebhookBiz) handleCheckoutExpired(ctx context.Context, session *stripego.CheckoutSession) error {
	order, err := biz.orderStore.FindDataWithCondition(ctx, map[string]interface{}{
		"stripe_session_id": session.ID,
	})
	if err != nil {
		if err == appCommon.RecordNotFound {
			biz.logger.WithSrc().Warnln("Order not found for session:", session.ID)
			return nil
		}
		biz.logger.WithSrc().Errorln(err)
		return appCommon.ErrCannotGetEntity(ordermodel.EntityName, err)
	}

	// Idempotency check: if already processed, skip.
	if order.PaymentStatus != ordermodel.PaymentStatusPending {
		return nil
	}

	if err := biz.orderStore.UpdateWithCondition(ctx, map[string]interface{}{
		"id": order.Id,
	}, map[string]interface{}{
		"payment_status": ordermodel.PaymentStatusFailed,
	}); err != nil {
		biz.logger.WithSrc().Errorln(err)
		return appCommon.ErrCannotUpdateEntity(ordermodel.EntityName, err)
	}

	biz.logger.Infoln("Payment expired for order:", order.Id)
	return nil
}
