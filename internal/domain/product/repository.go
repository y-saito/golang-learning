package product

import "context"

// Repository は Product 用の契約です。
// 実装は postgres / memory などを差し替え可能です。
type Repository interface {
	FindByID(ctx context.Context, id string) (*Product, error)
	List(ctx context.Context) ([]*Product, error)
	Save(ctx context.Context, p *Product) error
}
