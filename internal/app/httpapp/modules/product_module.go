package modules

import (
	"golang-learning/internal/domain/product"
	"golang-learning/internal/handler"
	"golang-learning/internal/service"
)

type ProductModule struct {
	Handler *handler.ProductHandler
}

func NewProductModule(repo product.Repository) *ProductModule {
	productService := service.NewProductService(repo)
	productHandler := handler.NewProductHandler(productService)
	return &ProductModule{
		Handler: productHandler,
	}
}
