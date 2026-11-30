package pricing

import "context"

type ProductProvider interface {
	GetProductPriceData(ctx context.Context, productID int64) (ProductPriceData, error)
}

type DiscountProvider interface {
	GetEligibleDiscounts(ctx context.Context, productID int64) ([]CampaignDiscount, error)
	GetEligibleDiscountsByProducts(ctx context.Context, productIDs []int64) (map[int64][]CampaignDiscount, error)
}

type Service interface {
	GetProductPrice(ctx context.Context, productID int64) (PriceResult, error)
	GetProductPrices(ctx context.Context, products []ProductPriceData) ([]PriceResult, error)
}

type service struct {
	productProvider ProductProvider
	discountProvider DiscountProvider
}

func NewService(productProvider ProductProvider, discountProvider DiscountProvider) Service {
	return &service{
		productProvider: productProvider,
		discountProvider: discountProvider,
	}
}

func (s *service) GetProductPrice(ctx context.Context, productID int64) (PriceResult, error) {
	if productID <= 0 {
		return PriceResult{}, ErrInvalidProductID
	}

	product, err := s.productProvider.GetProductPriceData(ctx, productID)
	if err != nil {
		return PriceResult{}, err
	}

	campaigns, err := s.discountProvider.GetEligibleDiscounts(ctx, productID)
	if err != nil {
		return PriceResult{}, err
	}

	input := PriceInput{
		ProductID: product.ProductID,
		BasePrice: product.BasePrice,
		Campaigns: campaigns,
	}

	return CalculatePrice(input)
}

func (s *service) GetProductPrices(ctx context.Context, products []ProductPriceData) ([]PriceResult, error) {
	if len(products) == 0 {
		return []PriceResult{}, nil
	}

	productIDs := make([]int64, 0, len(products))

	for _, product := range products {
		if product.ProductID <= 0 {
			return nil, ErrInvalidProductID
		}
		productIDs = append(productIDs, product.ProductID)
	}

	discounts, err := s.discountProvider.GetEligibleDiscountsByProducts(ctx, productIDs)
	if err != nil {
		return nil, err
	}

	results := make([]PriceResult, 0, len(products))

	for _, product := range products {
		input := PriceInput{
			ProductID: product.ProductID,
			BasePrice: product.BasePrice,
			Campaigns: discounts[product.ProductID],
		}

		result, err := CalculatePrice(input)
		if err != nil {
			return nil, err
		}

		results = append(results, result)
	}

	return results, nil
}