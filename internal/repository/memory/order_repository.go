package memory

import (
	"context"

	"golang-learning/internal/domain/order"
)

// OrderRepository は order.Repository の in-memory 実装です。
type OrderRepository struct {
	orders map[string]*order.Order
}

func NewOrderRepository(seed map[string]*order.Order) *OrderRepository {
	if seed == nil {
		seed = map[string]*order.Order{}
	}
	return &OrderRepository{orders: seed}
}

func (r *OrderRepository) FindByID(_ context.Context, id string) (*order.Order, error) {
	o, ok := r.orders[id]
	if !ok {
		return nil, order.ErrOrderNotFound
	}
	return o, nil
}

func (r *OrderRepository) FindByUserID(_ context.Context, userID string) ([]*order.Order, error) {
	items := make([]*order.Order, 0)
	for _, o := range r.orders {
		if o.UserID == userID {
			items = append(items, o)
		}
	}
	return items, nil
}

func (r *OrderRepository) Save(_ context.Context, o *order.Order) error {
	if o == nil {
		return nil
	}
	r.orders[o.ID] = o
	return nil
}
