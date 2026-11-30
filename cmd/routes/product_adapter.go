package routes

import (
	"context"

	"github.com/rahul810050/go-store/internal/pricing"
	"github.com/rahul810050/go-store/internal/products"
)


type productAdapter struct {
	service products.Service
}

func NewProductAdapter(service products.Service) pricing.ProductProvider {
	return &productAdapter{
		service: service,
	}
}

func (a *productAdapter) GetProductPriceData(ctx context.Context, productID int64) (pricing.ProductPriceData, error) {
	product, err := a.service.FindProductByID(ctx, productID)
	if err != nil {
		return pricing.ProductPriceData{}, err
	}
	return pricing.ProductPriceData{
		ProductID: product.ID,
		BasePrice: product.Price,
	}, nil
}