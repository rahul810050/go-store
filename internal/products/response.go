package products

import (
	repo "github.com/rahul810050/go-store/internal/adapters/postgresql/sqlc"
	"github.com/rahul810050/go-store/internal/pricing"
)


type ProductWithPrice struct {
	Product repo.Product	`json:"product"`
	Pricing pricing.PriceResult	`json:"pricing"`
}

type SearchProductsResponse struct {
	Query    string        `json:"query"`
	Total   int64         `json:"total"`
	Page    int           `json:"page"`
	Limit   int           `json:"limit"`
	Products []ProductWithPrice `json:"products"`
}