package service

import (
	"context"
	"errors"
	"time"

	"golang-learning/internal/domain/order"
)

// OrderService は Order のユースケースを扱います。
type OrderService struct {
	repo order.Repository
}

func NewOrderService(repo order.Repository) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) GetOrder(ctx context.Context, id string) (*order.Order, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	return s.repo.FindByID(ctx, id)
}

func (s *OrderService) CreateOrder(ctx context.Context, id, userID string, amountJPY int64) (*order.Order, error) {
	o, err := order.New(id, userID, amountJPY, time.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.Save(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}
