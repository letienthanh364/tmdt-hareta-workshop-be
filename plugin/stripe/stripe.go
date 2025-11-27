package stripe

import (
	"flag"

	"github.com/leductoan3082004/go-sdk/logger"
	stripego "github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/checkout/session"
	"github.com/stripe/stripe-go/v76/webhook"
)

type StripePlugin struct {
	name          string
	logger        logger.Logger
	secretKey     string
	webhookSecret string
	successURL    string
	cancelURL     string
}

func NewStripePlugin(name string) *StripePlugin {
	return &StripePlugin{
		name: name,
	}
}

func (s *StripePlugin) GetPrefix() string {
	return s.name
}

func (s *StripePlugin) Get() interface{} {
	return s
}

func (s *StripePlugin) Name() string {
	return s.name
}

func (s *StripePlugin) InitFlags() {
	flag.StringVar(&s.secretKey, s.name+"-secret-key", "", "Stripe secret key")
	flag.StringVar(&s.webhookSecret, s.name+"-webhook-secret", "", "Stripe webhook secret")
	flag.StringVar(&s.successURL, s.name+"-success-url", "", "Stripe checkout success URL")
	flag.StringVar(&s.cancelURL, s.name+"-cancel-url", "", "Stripe checkout cancel URL")
}

func (s *StripePlugin) Configure() error {
	s.logger = logger.GetCurrent().GetLogger(s.name)
	stripego.Key = s.secretKey
	s.logger.Infoln("Stripe plugin configured")
	return nil
}

func (s *StripePlugin) Run() error {
	return s.Configure()
}

func (s *StripePlugin) Stop() <-chan bool {
	c := make(chan bool)
	close(c)
	return c
}

func (s *StripePlugin) GetWebhookSecret() string {
	return s.webhookSecret
}

func (s *StripePlugin) GetSuccessURL() string {
	return s.successURL
}

func (s *StripePlugin) GetCancelURL() string {
	return s.cancelURL
}

type CheckoutItem struct {
	Name     string
	Quantity int64
	Price    int64
}

// CreateCheckoutSession creates a new Stripe checkout session and returns the session ID and URL.
func (s *StripePlugin) CreateCheckoutSession(orderID string, email string, items []CheckoutItem) (*stripego.CheckoutSession, error) {
	lineItems := make([]*stripego.CheckoutSessionLineItemParams, len(items))
	for i, item := range items {
		lineItems[i] = &stripego.CheckoutSessionLineItemParams{
			PriceData: &stripego.CheckoutSessionLineItemPriceDataParams{
				Currency: stripego.String("vnd"),
				ProductData: &stripego.CheckoutSessionLineItemPriceDataProductDataParams{
					Name: stripego.String(item.Name),
				},
				UnitAmount: stripego.Int64(item.Price),
			},
			Quantity: stripego.Int64(item.Quantity),
		}
	}

	params := &stripego.CheckoutSessionParams{
		PaymentMethodTypes: stripego.StringSlice([]string{"card"}),
		LineItems:          lineItems,
		Mode:               stripego.String(string(stripego.CheckoutSessionModePayment)),
		SuccessURL:         stripego.String(s.successURL),
		CancelURL:          stripego.String(s.cancelURL),
		CustomerEmail:      stripego.String(email),
		ClientReferenceID:  stripego.String(orderID),
	}

	sess, err := session.New(params)
	if err != nil {
		s.logger.Errorln("Failed to create checkout session:", err)
		return nil, err
	}

	return sess, nil
}

// VerifyWebhookSignature verifies the Stripe webhook signature and returns the event.
func (s *StripePlugin) VerifyWebhookSignature(payload []byte, signature string) (*stripego.Event, error) {
	event, err := webhook.ConstructEventWithOptions(payload, signature, s.webhookSecret, webhook.ConstructEventOptions{
		IgnoreAPIVersionMismatch: true,
	})
	if err != nil {
		s.logger.Errorln("Failed to verify webhook signature:", err)
		return nil, err
	}
	return &event, nil
}

// GetCheckoutSession retrieves an existing checkout session by ID.
func (s *StripePlugin) GetCheckoutSession(sessionID string) (*stripego.CheckoutSession, error) {
	sess, err := session.Get(sessionID, nil)
	if err != nil {
		s.logger.Errorln("Failed to get checkout session:", err)
		return nil, err
	}
	return sess, nil
}
