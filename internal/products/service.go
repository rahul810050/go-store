package products

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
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
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *svc {
	return &svc{
		repo: repo.New(db),
		db: db,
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
	if len(data) == 0 {
		return []repo.Product{}, nil
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	qtx := repo.New(tx)

	createdProducts := make([]repo.Product, 0, len(data))

	for _, product := range data {
		created, err := qtx.CreateProduct(ctx, product)
		if err != nil {
			return nil, err
		}

		createdProducts = append(createdProducts, created)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return createdProducts, nil
}