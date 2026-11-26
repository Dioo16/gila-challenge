package domain

import (
	"math"
	"strings"
	"time"
)

const (
	DeliveryExpressDays  = 2
	DeliveryStandardDays = 5
	shippingTaxRate      = 0.08
)

type Address struct {
	Line1      string `json:"line1" bson:"line1"`
	City       string `json:"city" bson:"city"`
	Region     string `json:"region" bson:"region"`
	PostalCode string `json:"postal_code" bson:"postal_code"`
	Country    string `json:"country" bson:"country"`
}

type Shipment struct {
	Address      Address
	Shipping     float64
	ShippingTax  float64
	DeliveryDays int
	ArrivesAt    time.Time
}

func (a Address) Normalize() (Address, error) {
	a.Line1 = CleanText(a.Line1)
	a.City = CleanText(a.City)
	a.Region = CleanText(a.Region)
	a.PostalCode = CleanText(a.PostalCode)
	a.Country = CleanText(a.Country)
	if a.Line1 == "" || a.City == "" || a.PostalCode == "" || a.Country == "" {
		return Address{}, ErrAddressRequired
	}
	if len(a.Line1) > 120 || len(a.City) > 80 || len(a.Region) > 80 || len(a.PostalCode) > 20 || len(a.Country) > 60 {
		return Address{}, ErrAddressRequired
	}
	return a, nil
}

func QuoteShipment(weightKg float64, days int, orderedAt time.Time) (Shipment, error) {
	if weightKg < 0 {
		weightKg = 0
	}
	var base, perKg float64
	switch days {
	case DeliveryStandardDays:
		base, perKg = 4, 0.4
	case DeliveryExpressDays:
		base, perKg = 12, 1.2
	default:
		return Shipment{}, ErrDeliveryInvalid
	}
	shipping := RoundMoney(base + perKg*weightKg)
	return Shipment{
		Shipping:     shipping,
		ShippingTax:  RoundMoney(shipping * shippingTaxRate),
		DeliveryDays: days,
		ArrivesAt:    addBusinessDays(orderedAt.UTC(), days),
	}, nil
}

func RoundMoney(v float64) float64 {
	return math.Round(v*100) / 100
}

func addBusinessDays(start time.Time, days int) time.Time {
	t := start
	added := 0
	for added < days {
		t = t.AddDate(0, 0, 1)
		if t.Weekday() != time.Saturday && t.Weekday() != time.Sunday {
			added++
		}
	}
	return t
}

func ReviewAuthor(name, email string) string {
	name = CleanText(name)
	if name != "" {
		return name
	}
	email = strings.TrimSpace(email)
	if i := strings.IndexByte(email, '@'); i > 0 {
		return email[:i]
	}
	return "Customer"
}
