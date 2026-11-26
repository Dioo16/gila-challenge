package domain

import "testing"

func TestSanitizeProductTableDriven(t *testing.T) {
	tests := []struct {
		name     string
		in       ProductInput
		wantErr  bool
		wantName string
		wantCat  string
	}{
		{
			name:     "strips html and defaults category",
			in:       ProductInput{SKU: "SKU-1", Name: "<b>Shoes</b>", Description: "nice", Price: 10, Stock: 2},
			wantName: "Shoes",
			wantCat:  "Uncategorized",
		},
		{
			name:    "missing sku",
			in:      ProductInput{Name: "Only name", Price: 1, Stock: 1},
			wantErr: true,
		},
		{
			name:    "negative price",
			in:      ProductInput{SKU: "A", Name: "A", Price: -1, Stock: 1},
			wantErr: true,
		},
		{
			name:    "blank name",
			in:      ProductInput{SKU: "A", Name: " <b></b> ", Price: 1, Stock: 1},
			wantErr: true,
		},
		{
			name:    "unsafe sku",
			in:      ProductInput{SKU: "<script>", Name: "A", Price: 1, Stock: 1},
			wantErr: true,
		},
		{
			name:    "negative weight",
			in:      ProductInput{SKU: "A", Name: "A", Price: 1, Stock: 1, WeightKg: -1},
			wantErr: true,
		},
		{
			name:    "negative stock",
			in:      ProductInput{SKU: "A", Name: "A", Price: 1, Stock: -1},
			wantErr: true,
		},
		{
			name:     "keeps valid product",
			in:       ProductInput{SKU: "RS-1", Name: "Running Shoes", Category: "Footwear", Price: 89.99, Stock: 10, WeightKg: 0.3},
			wantName: "Running Shoes",
			wantCat:  "Footwear",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SanitizeProduct(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("SanitizeProduct() error = %v", err)
			}
			if got.Name != tt.wantName {
				t.Errorf("Name = %q; want %q", got.Name, tt.wantName)
			}
			if got.Category != tt.wantCat {
				t.Errorf("Category = %q; want %q", got.Category, tt.wantCat)
			}
		})
	}
}

func TestContainsDangerousMarkupTableDriven(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{name: "script tag", in: `<script>alert('xss')</script>`, want: true},
		{name: "plain text", in: `Normal product`, want: false},
		{name: "html bold", in: `<b>bold</b>`, want: true},
		{name: "javascript uri", in: `javascript:alert(1)`, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ContainsDangerousMarkup(tt.in); got != tt.want {
				t.Errorf("ContainsDangerousMarkup(%q) = %v; want %v", tt.in, got, tt.want)
			}
		})
	}
}
