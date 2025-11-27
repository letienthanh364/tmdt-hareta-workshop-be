package paymentgin

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"gorm.io/gorm"
	"hareta/appCommon"
	paymentbiz "hareta/modules/payment/biz"
	orderstorage "hareta/modules/order/storage"
	"hareta/plugin/stripe"
)

func HandleWebhook(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		payload, err := io.ReadAll(c.Request.Body)
		if err != nil {
			panic(appCommon.ErrInvalidRequest(err))
		}

		signature := c.GetHeader("Stripe-Signature")
		if signature == "" {
			panic(appCommon.ErrInvalidRequest(nil))
		}

		db := sc.MustGet(appCommon.PluginGorm).(*gorm.DB)
		stripePlugin := sc.MustGet(appCommon.PluginStripe).(*stripe.StripePlugin)

		orderStore := orderstorage.NewSQLStore(db)

		biz := paymentbiz.NewHandleWebhookBiz(orderStore, stripePlugin)

		if err := biz.HandleWebhook(c.Request.Context(), payload, signature); err != nil {
			panic(err)
		}

		c.JSON(http.StatusOK, gin.H{"received": true})
	}
}
