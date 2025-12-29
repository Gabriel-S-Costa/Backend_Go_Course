package products

import (
	repo "backend_go_course/internal/adapters/postgresql/sqlc"
	"context"
)

type ServiceInterface interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	FindProductById(ctx context.Context, productId int64) (repo.Product, error)
}

type ProductService struct {
	repo repo.Querier
}

func New(repo repo.Querier) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *ProductService) FindProductById(ctx context.Context, productId int64) (repo.Product, error) {
	return s.repo.FindProductByID(ctx, productId)
}