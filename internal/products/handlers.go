package products

import (
	// "encode/json"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	repo "github.com/rahul810050/go-store/internal/adapters/postgresql/sqlc"
	"github.com/rahul810050/go-store/internal/jsonwriter"
	"github.com/rahul810050/go-store/internal/pricing"
)

type handler struct {
	service Service
	pricingService pricing.Service
}

func NewHandler(service Service, pricingService pricing.Service) *handler {
	return &handler{
		service: service,
		pricingService: pricingService,
	}
}

func isValidId(s string) bool {
	if len(s) <= 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	priceData := make([]pricing.ProductPriceData, 0, len(products))

	for _, product := range products {
		priceData = append(priceData, pricing.ProductPriceData{
			ProductID: product.ID,
			BasePrice: int64(product.Price),
		})
	}

	prices, err := h.pricingService.GetProductPrices(r.Context(), priceData)
	if err != nil {
		log.Println(err)
		http.Error(w, "Failed to calculate product prices", http.StatusInternalServerError)
		return
	}

	response := make([]ProductWithPrice, 0, len(products))

	for i, product := range products {
		response = append(response, ProductWithPrice{
			Product: product,
			Pricing: prices[i],
		})
	}

	jsonwriter.Write(w, http.StatusOK, response)
}

func (h *handler) FindProductByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if !isValidId(idStr) {
		http.Error(w, "ID must contain only digits", http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Product ID out of range", http.StatusBadRequest)
		return
	}
	product, err := h.service.FindProductByID(r.Context(), id)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return 
	}
	price, err := h.pricingService.GetProductPrice(r.Context(), id)
	if err != nil {
		log.Println(err)
		http.Error(w, "Failed to calculate product price", http.StatusInternalServerError)
		return
	}
	response := ProductWithPrice{
		Product: product,
		Pricing: price,
	}
	jsonwriter.Write(w, http.StatusOK, response)
}

func (h *handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Products []repo.CreateProductParams `json:"products"`
	}

	defer r.Body.Close()

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	if len(input.Products) == 0 {
		http.Error(w, "At least one product is required", http.StatusBadRequest)
		return
	}

	for _, product := range input.Products {
		if product.Name == "" || product.Price < 0 || product.Quantity < 0 {
			http.Error(
				w,
				"Each product must have a name, non-negative price and quantity",
				http.StatusBadRequest,
			)
			return
		}
	}

	createdProducts, err := h.service.CreateProducts(r.Context(), input.Products)
	if err != nil {
		log.Println(err)
		http.Error(w, "Failed to create products", http.StatusInternalServerError)
		return
	}

	jsonwriter.Write(w, http.StatusCreated, createdProducts)
}