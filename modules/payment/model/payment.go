package paymentmodel

const EntityName = "Payment"

type CheckoutRequest struct {
	OrderId string `json:"order_id" binding:"required"`
}

type CheckoutResponse struct {
	CheckoutURL string `json:"checkout_url"`
	SessionId   string `json:"session_id"`
}
