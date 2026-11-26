package payment

import (
	"context"
	"strings"
	"testing"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

func TestFakeProviderCreateCheckout(t *testing.T) {
	p := FakeProvider{FrontendBaseURL: "http://localhost:5173"}
	if p.Name() != domain.PaymentProviderFake {
		t.Fatalf("unexpected provider %s", p.Name())
	}
	session, err := p.CreateCheckout(context.Background(), domain.Order{ID: "order-1"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(session.URL, "order-1") {
		t.Fatalf("url missing order id: %s", session.URL)
	}
	if session.SessionID == "" {
		t.Fatal("expected session id")
	}
	if err := p.Paid(context.Background(), domain.Order{}); err != nil {
		t.Fatal(err)
	}
	if err := p.Refund(context.Background(), domain.Order{}); err == nil {
		t.Fatal("expected fake refund to be rejected")
	}
	p.Abandon(context.Background(), "session-1")
}
