package services

import (
	repo "backend_go_course/internal/adapters/postgresql/sqlc"
	models "backend_go_course/internal/orders"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var (
	ErrProductNotFound = errors.New("product not found")
	ErrProductNoStock  = errors.New("product has not enough stock")
)

type OrderServiceInterface interface {
	PlaceOrder(ctx context.Context, tempOrder models.CreateOrderParams) (repo.Order, error)
}

type OrderService struct {
	repo *repo.Queries
	db   *pgx.Conn
}

func New(repo *repo.Queries, db *pgx.Conn) *OrderService {
	return &OrderService{
		repo: repo,
		db:   db,
	}
}

func (s *OrderService) PlaceOrder(ctx context.Context, tempOrder models.CreateOrderParams) (repo.Order, error) {
	if tempOrder.CustomerID == 0 {
		return repo.Order{}, fmt.Errorf("customer ID is required")
	}

	if len(tempOrder.Items) == 0 {
		return repo.Order{}, fmt.Errorf("at least one item is required")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Order{}, err
	}

	defer tx.Rollback(ctx)

	qtx := s.repo.WithTx(tx)

	order, err := qtx.CreateOrder(ctx, tempOrder.CustomerID)
	if err != nil {
		return repo.Order{}, err
	}

	for _, item := range tempOrder.Items {
		product, err := qtx.FindProductByID(ctx, item.ProductID)
		if err != nil {
			return repo.Order{}, ErrProductNotFound
		}

		if product.Quantity < item.Quantity {
			return repo.Order{}, ErrProductNoStock
		}

		orderRepo := repo.CreateOrderItemParams{
			OrderID:    order.ID,
			ProductID:  product.ID,
			Quantity:   item.Quantity,
			PriceCents: product.PriceInCenters,
		}

		_, err = qtx.CreateOrderItem(ctx, orderRepo)
		if err != nil {
			return repo.Order{}, err
		}

		// TODO: Challange update the product stock quantity after buy a item.
	}

	tx.Commit(ctx)
	return order, nil
}
