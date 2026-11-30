package products

import (
	"context"

	repo "github.com/rahul810050/go-store/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	FindProductByID(ctx context.Context, id int64) (repo.Product, error)
	CreateProduct(ctx context.Context, data repo.CreateProductParams) (repo.Product, error)
	CreateProducts(ctx context.Context, data []repo.CreateProductParams) ([]repo.Product, error)
}

type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) *svc {
	return &svc{
		repo: repo,
	}
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *svc) FindProductByID(ctx context.Context, id int64) (repo.Product, error) {
	return s.repo.FindProductByID(ctx, id)
}

func (s *svc) CreateProduct(ctx context.Context, data repo.CreateProductParams) (repo.Product, error) {
	return s.repo.CreateProduct(ctx, data)
}

func (s *svc) CreateProducts(ctx context.Context, data []repo.CreateProductParams) ([]repo.Product, error) {
	createdProducts := make([]repo.Product, 0, len(data))

	for _, product := range data {
		created, err := s.repo.CreateProduct(ctx, product)
		if err != nil {
			return nil, err
		}

		createdProducts = append(createdProducts, created)
	}

	return createdProducts, nil
}