package order

import "context"

// Repository は Order 用の契約です。
// 「モデルごとに interface を分ける」例として追加しています。
type Repository interface {
	FindByID(ctx context.Context, id string) (*Order, error)
	FindByUserID(ctx context.Context, userID string) ([]*Order, error)
	Save(ctx context.Context, o *Order) error
}
