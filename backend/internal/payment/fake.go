package payment

import (
	"context"
	"fmt"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/google/uuid"
)

type FakeProvider struct {
	FrontendBaseURL string
}

func (p FakeProvider) Name() domain.PaymentProvider {
	return domain.PaymentProviderFake
}

func (p FakeProvider) CreateCheckout(ctx context.Context, order domain.Order) (domain.CheckoutSession, error) {
	_ = ctx
	sessionID := "fake_" + uuid.NewString()
	url := fmt.Sprintf("%s/checkout/success?order_id=%s&provider=%s", p.FrontendBaseURL, order.ID, commons.PaymentProviderFake)
	return domain.CheckoutSession{URL: url, SessionID: sessionID}, nil
}

func (p FakeProvider) Paid(context.Context, domain.Order) error { return nil }

func (p FakeProvider) Refund(context.Context, domain.Order) error {
	return commons.WithMessage(commons.ErrValidation, "only a Stripe payment can be refunded")
}

func (p FakeProvider) Abandon(context.Context, string) {
	return
}
