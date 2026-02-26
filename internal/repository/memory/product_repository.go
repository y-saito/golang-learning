package memory

import (
	"context"

	"golang-learning/internal/domain/product"
)

// ProductRepository は product.Repository の in-memory 実装です。
// PHP/Node.js の「モックDB」相当として、学習・ローカル確認で使います。
type ProductRepository struct {
	products map[string]*product.Product
}

func NewProductRepository(seed map[string]*product.Product) *ProductRepository {
	if seed == nil {
		seed = map[string]*product.Product{}
	}
	return &ProductRepository{products: seed}
}

func (r *ProductRepository) FindByID(_ context.Context, id string) (*product.Product, error) {
	p, ok := r.products[id]
	if !ok {
		return nil, product.ErrProductNotFound
	}
	return p, nil
}

func (r *ProductRepository) List(_ context.Context) ([]*product.Product, error) {
	items := make([]*product.Product, 0, len(r.products))
	for _, p := range r.products {
		items = append(items, p)
	}
	return items, nil
}

func (r *ProductRepository) Save(_ context.Context, p *product.Product) error {
	if p == nil {
		return nil
	}
	r.products[p.ID] = p
	return nil
}
