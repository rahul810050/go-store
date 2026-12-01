package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/rahul810050/go-store/internal/middleware"
	"github.com/rahul810050/go-store/internal/pricing"
	"github.com/rahul810050/go-store/internal/products"
)

func RegisterProductRoutes(r chi.Router, productService products.Service, pricingService pricing.Service) {
    productHandler := products.NewHandler(productService, pricingService)

    r.Route("/products", func(r chi.Router) {
        r.Get("/", productHandler.ListProducts)
		r.Get("/search", productHandler.SearchProducts)
        r.Get("/{id}", productHandler.FindProductByID)
        r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware)
			r.Use(middleware.RequireAdmin)
			r.Post("/", productHandler.CreateProduct)
		})
    })
}