package product

import "errors"

// Product は商品ドメインの最小エンティティです。
// user, order と同じく、まずは業務ルールをここに集約します。
type Product struct {
	ID       string
	Name     string
	PriceJPY int64
}

// New は Product 生成時のルールを保証します。
func New(id, name string, priceJPY int64) (*Product, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	if name == "" {
		return nil, errors.New("name is required")
	}
	if priceJPY <= 0 {
		return nil, errors.New("price must be positive")
	}

	return &Product{
		ID:       id,
		Name:     name,
		PriceJPY: priceJPY,
	}, nil
}
