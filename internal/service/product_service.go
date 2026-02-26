package service

import (
	"context"
	"errors"

	"golang-learning/internal/domain/product"
)

// ProductService は Product のユースケースを管理します。
// handler から呼ばれ、repository へアクセスします。
type ProductService struct {
	repo product.Repository
}

func NewProductService(repo product.Repository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) GetProduct(ctx context.Context, id string) (*product.Product, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	return s.repo.FindByID(ctx, id)
}

func (s *ProductService) CreateProduct(ctx context.Context, id, name string, priceJPY int64) (*product.Product, error) {
	p, err := product.New(id, name, priceJPY)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Save(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}
