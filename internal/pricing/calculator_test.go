package pricing

import (
	"errors"
	"testing"
)

func TestCalculatePrice_NoCampaigns(t *testing.T) {
	input := PriceInput{
		ProductID:  1,
		BasePrice: 100000, 
		Campaigns:  nil,
	}

	got, err := CalculatePrice(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := PriceResult{
		ProductID:          1,
		BasePrice:          100000,
		FinalPrice:         100000,
		DiscountAmount:     0,
		AppliedCampaignID:  nil,
		DiscountType:       "",
		DiscountValue:      0,
	}

	if got.ProductID != want.ProductID {
		t.Errorf("ProductID = %d, want %d", got.ProductID, want.ProductID)
	}

	if got.BasePrice != want.BasePrice {
		t.Errorf("BasePrice = %d, want %d", got.BasePrice, want.BasePrice)
	}

	if got.FinalPrice != want.FinalPrice {
		t.Errorf("FinalPrice = %d, want %d", got.FinalPrice, want.FinalPrice)
	}

	if got.DiscountAmount != want.DiscountAmount {
		t.Errorf("DiscountAmount = %d, want %d", got.DiscountAmount, want.DiscountAmount)
	}

	if got.AppliedCampaignID != want.AppliedCampaignID {
		t.Errorf("AppliedCampaignID = %v, want %v", got.AppliedCampaignID, want.AppliedCampaignID)
	}

	if got.DiscountType != want.DiscountType {
		t.Errorf("DiscountType = %q, want %q", got.DiscountType, want.DiscountType)
	}

	if got.DiscountValue != want.DiscountValue {
		t.Errorf("DiscountValue = %d, want %d", got.DiscountValue, want.DiscountValue)
	}
}

func TestCalculatePrice_PercentageDiscount(t *testing.T) {
	input := PriceInput{
		ProductID:  1,
		BasePrice: 100000,
		Campaigns: []CampaignDiscount{
			{
				CampaignID:     10,
				DiscountType:   "percentage",
				DiscountValue:  15,
			},
		},
	}

	got, err := CalculatePrice(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := PriceResult{
		ProductID:         1,
		BasePrice:         100000,
		FinalPrice:        85000,
		DiscountAmount:    15000,
		AppliedCampaignID: func() *int64 {
			id := int64(10)
			return &id
		}(),
		DiscountType:      "percentage",
		DiscountValue:     15,
	}

	if got.ProductID != want.ProductID ||
		got.BasePrice != want.BasePrice ||
		got.FinalPrice != want.FinalPrice ||
		got.DiscountAmount != want.DiscountAmount ||
		got.DiscountType != want.DiscountType ||
		got.DiscountValue != want.DiscountValue {
		t.Errorf("got %+v, want %+v", got, want)
	}

	if got.AppliedCampaignID == nil || *got.AppliedCampaignID != 10 {
		t.Errorf("AppliedCampaignID = %v, want 10", got.AppliedCampaignID)
	}
}

func TestCalculatePrice_FixedDiscount(t *testing.T) {
	input := PriceInput{
		ProductID:  2,
		BasePrice: 100000,
		Campaigns: []CampaignDiscount{
			{
				CampaignID:    20,
				DiscountType:  "fixed",
				DiscountValue: 20000,
			},
		},
	}

	got, err := CalculatePrice(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.FinalPrice != 80000 {
		t.Errorf("FinalPrice = %d, want 80000", got.FinalPrice)
	}

	if got.DiscountAmount != 20000 {
		t.Errorf("DiscountAmount = %d, want 20000", got.DiscountAmount)
	}

	if got.AppliedCampaignID == nil || *got.AppliedCampaignID != 20 {
		t.Errorf("AppliedCampaignID = %v, want 20", got.AppliedCampaignID)
	}

	if got.DiscountType != "fixed" {
		t.Errorf("DiscountType = %q, want fixed", got.DiscountType)
	}

	if got.DiscountValue != 20000 {
		t.Errorf("DiscountValue = %d, want 20000", got.DiscountValue)
	}
}

func TestCalculatePrice_DiscountExceedsBasePrice(t *testing.T) {
	input := PriceInput{
		ProductID: 3,
		BasePrice: 50000,
		Campaigns: []CampaignDiscount{
			{
				CampaignID:    30,
				DiscountType:  "fixed",
				DiscountValue: 80000,
			},
		},
	}

	got, err := CalculatePrice(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.DiscountAmount != 50000 {
		t.Errorf("DiscountAmount = %d, want 50000", got.DiscountAmount)
	}

	if got.FinalPrice != 0 {
		t.Errorf("FinalPrice = %d, want 0", got.FinalPrice)
	}
}

func TestCalculatePrice_BestCampaignWins(t *testing.T) {
	input := PriceInput{
		ProductID: 1,
		BasePrice: 100000,
		Campaigns: []CampaignDiscount{
			{
				CampaignID:    101,
				DiscountType:  "percentage",
				DiscountValue: 10,
			},
			{
				CampaignID:    102,
				DiscountType:  "percentage",
				DiscountValue: 15,
			},
			{
				CampaignID:    103,
				DiscountType:  "fixed",
				DiscountValue: 20000,
			},
		},
	}

	got, err := CalculatePrice(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.DiscountAmount != 20000 {
		t.Errorf("DiscountAmount = %d, want 20000", got.DiscountAmount)
	}

	if got.FinalPrice != 80000 {
		t.Errorf("FinalPrice = %d, want 80000", got.FinalPrice)
	}

	if got.AppliedCampaignID == nil || *got.AppliedCampaignID != 103 {
		t.Errorf("AppliedCampaignID = %v, want 103", got.AppliedCampaignID)
	}

	if got.DiscountType != "fixed" {
		t.Errorf("DiscountType = %q, want fixed", got.DiscountType)
	}

	if got.DiscountValue != 20000 {
		t.Errorf("DiscountValue = %d, want 20000", got.DiscountValue)
	}
}

func TestCalculatePrice_EqualDiscountsFirstCampaignWins(t *testing.T) {
	input := PriceInput{
		ProductID: 1,
		BasePrice: 100000,
		Campaigns: []CampaignDiscount{
			{
				CampaignID:    201,
				DiscountType:  "percentage",
				DiscountValue: 20,
			},
			{
				CampaignID:    202,
				DiscountType:  "fixed",
				DiscountValue: 20000,
			},
		},
	}

	got, err := CalculatePrice(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.DiscountAmount != 20000 {
		t.Errorf("DiscountAmount = %d, want 20000", got.DiscountAmount)
	}

	if got.FinalPrice != 80000 {
		t.Errorf("FinalPrice = %d, want 80000", got.FinalPrice)
	}

	if got.AppliedCampaignID == nil || *got.AppliedCampaignID != 201 {
		t.Errorf("AppliedCampaignID = %v, want 201", got.AppliedCampaignID)
	}

	if got.DiscountType != "percentage" {
		t.Errorf("DiscountType = %q, want percentage", got.DiscountType)
	}

	if got.DiscountValue != 20 {
		t.Errorf("DiscountValue = %d, want 20", got.DiscountValue)
	}
}

func TestCalculatePrice_PercentageRounding(t *testing.T) {
	input := PriceInput{
		ProductID: 1,
		BasePrice: 12345,
		Campaigns: []CampaignDiscount{
			{
				CampaignID:    301,
				DiscountType:  "percentage",
				DiscountValue: 15,
			},
		},
	}

	got, err := CalculatePrice(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.DiscountAmount != 1852 {
		t.Errorf("DiscountAmount = %d, want 1852", got.DiscountAmount)
	}

	if got.FinalPrice != 10493 {
		t.Errorf("FinalPrice = %d, want 10493", got.FinalPrice)
	}
}

func TestCalculatePrice_InvalidProductID(t *testing.T) {
	input := PriceInput{
		ProductID: 0,
		BasePrice: 10000,
	}

	_, err := CalculatePrice(input)

	if !errors.Is(err, ErrInvalidProductID) {
		t.Errorf("error = %v, want %v", err, ErrInvalidProductID)
	}
}

func TestCalculatePrice_NegativeBasePrice(t *testing.T) {
	input := PriceInput{
		ProductID: 1,
		BasePrice: -100,
	}

	_, err := CalculatePrice(input)

	if !errors.Is(err, ErrInvalidBasePrice) {
		t.Errorf("error = %v, want %v", err, ErrInvalidBasePrice)
	}
}

func TestCalculatePrice_InvalidCampaignID(t *testing.T) {
	input := PriceInput{
		ProductID: 1,
		BasePrice: 10000,
		Campaigns: []CampaignDiscount{
			{
				CampaignID:    0,
				DiscountType:  "percentage",
				DiscountValue: 10,
			},
		},
	}

	_, err := CalculatePrice(input)

	if !errors.Is(err, ErrInvalidCampaignID) {
		t.Errorf("error = %v, want %v", err, ErrInvalidCampaignID)
	}
}

func TestCalculatePrice_ZeroDiscountValue(t *testing.T) {
	input := PriceInput{
		ProductID: 1,
		BasePrice: 10000,
		Campaigns: []CampaignDiscount{
			{
				CampaignID:    401,
				DiscountType:  "fixed",
				DiscountValue: 0,
			},
		},
	}

	_, err := CalculatePrice(input)

	if !errors.Is(err, ErrInvalidDiscount) {
		t.Errorf("error = %v, want %v", err, ErrInvalidDiscount)
	}
}

func TestCalculatePrice_PercentageAbove100(t *testing.T) {
	input := PriceInput{
		ProductID: 1,
		BasePrice: 10000,
		Campaigns: []CampaignDiscount{
			{
				CampaignID:    402,
				DiscountType:  "percentage",
				DiscountValue: 101,
			},
		},
	}

	_, err := CalculatePrice(input)

	if !errors.Is(err, ErrInvalidDiscount) {
		t.Errorf("error = %v, want %v", err, ErrInvalidDiscount)
	}
}

func TestCalculatePrice_InvalidDiscountType(t *testing.T) {
	input := PriceInput{
		ProductID: 1,
		BasePrice: 10000,
		Campaigns: []CampaignDiscount{
			{
				CampaignID:    403,
				DiscountType:  "flat_percentage",
				DiscountValue: 10,
			},
		},
	}

	_, err := CalculatePrice(input)

	if !errors.Is(err, ErrInvalidDiscount) {
		t.Errorf("error = %v, want %v", err, ErrInvalidDiscount)
	}
}

func TestCalculatePrice_ZeroBasePrice(t *testing.T) {
	input := PriceInput{
		ProductID: 1,
		BasePrice: 0,
		Campaigns: []CampaignDiscount{
			{
				CampaignID:    404,
				DiscountType:  "percentage",
				DiscountValue: 20,
			},
		},
	}

	got, err := CalculatePrice(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.FinalPrice != 0 {
		t.Errorf("FinalPrice = %d, want 0", got.FinalPrice)
	}

	if got.DiscountAmount != 0 {
		t.Errorf("DiscountAmount = %d, want 0", got.DiscountAmount)
	}

	if got.AppliedCampaignID != nil {
		t.Errorf("AppliedCampaignID = %v, want nil", got.AppliedCampaignID)
	}
}
