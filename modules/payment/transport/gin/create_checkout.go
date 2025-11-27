package paymentgin

import (
	"net/http"

	"github.com/gin-gonic/gin"
	goservice "github.com/leductoan3082004/go-sdk"
	"gorm.io/gorm"
	"hareta/appCommon"
	itemorderstorage "hareta/modules/item_order/storage"
	paymentbiz "hareta/modules/payment/biz"
	paymentmodel "hareta/modules/payment/model"
	orderstorage "hareta/modules/order/storage"
	"hareta/plugin/stripe"
)

func CreateCheckout(sc goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req paymentmodel.CheckoutRequest
		if err := c.ShouldBind(&req); err != nil {
			panic(appCommon.ErrInvalidRequest(err))
		}

		db := sc.MustGet(appCommon.PluginGorm).(*gorm.DB)
		stripePlugin := sc.MustGet(appCommon.PluginStripe).(*stripe.StripePlugin)

		orderStore := orderstorage.NewSQLStore(db)
		itemOrderStore := itemorderstorage.NewSQLStore(db)

		biz := paymentbiz.NewCreateCheckoutBiz(orderStore, orderStore, itemOrderStore, stripePlugin)

		res, err := biz.CreateCheckout(c.Request.Context(), &req)
		if err != nil {
			panic(err)
		}

		c.JSON(http.StatusOK, appCommon.SimpleSuccessResponse(res))
	}
}
