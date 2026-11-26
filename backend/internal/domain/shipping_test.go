package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestQuoteShipmentAndReviewAuthor(t *testing.T) {
	got, err := QuoteShipment(-1, DeliveryStandardDays, time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC))
	if err != nil || got.Shipping != 4 || got.DeliveryDays != DeliveryStandardDays {
		t.Fatalf("standard = %+v, %v", got, err)
	}
	express, err := QuoteShipment(10, DeliveryExpressDays, time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC))
	if err != nil || express.Shipping != 24 || express.ShippingTax != 1.92 {
		t.Fatalf("express = %+v, %v", express, err)
	}
	if _, err := QuoteShipment(1, 3, time.Now()); !errors.Is(err, ErrDeliveryInvalid) {
		t.Fatalf("invalid days error = %v", err)
	}

	if got := ReviewAuthor(" <b>Ada</b> ", "ignored@example.com"); got != "Ada" {
		t.Fatalf("name author %q", got)
	}
	if got := ReviewAuthor("", " ada@example.com "); got != "ada" {
		t.Fatalf("email author %q", got)
	}
	if got := ReviewAuthor("", "not-an-email"); got != "Customer" {
		t.Fatalf("fallback author %q", got)
	}

	if _, err := (Address{City: "Austin", PostalCode: "78701", Country: "US"}).Normalize(); !errors.Is(err, ErrAddressRequired) {
		t.Fatalf("missing line error = %v", err)
	}
	long := strings.Repeat("a", 121)
	if _, err := (Address{Line1: long, City: "Austin", PostalCode: "78701", Country: "US"}).Normalize(); !errors.Is(err, ErrAddressRequired) {
		t.Fatalf("long line error = %v", err)
	}
	ok, err := (Address{Line1: " 1 Main ", City: "Austin", PostalCode: "78701", Country: "US"}).Normalize()
	if err != nil || ok.Line1 != "1 Main" {
		t.Fatalf("normalized = %+v, %v", ok, err)
	}

	admin := Actor{UserID: "a", Role: UserRoleAdmin}
	owner := Actor{UserID: "u1", Role: UserRoleCustomer}
	if !admin.Allowed("someone") || !owner.Allowed("u1") || owner.Allowed("other") {
		t.Fatal("unexpected actor access")
	}
}
