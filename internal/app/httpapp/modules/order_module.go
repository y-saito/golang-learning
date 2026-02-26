package modules

import (
	"golang-learning/internal/domain/order"
	"golang-learning/internal/handler"
	"golang-learning/internal/service"
)

type OrderModule struct {
	Handler *handler.OrderHandler
}

func NewOrderModule(repo order.Repository) *OrderModule {
	orderService := service.NewOrderService(repo)
	orderHandler := handler.NewOrderHandler(orderService)
	return &OrderModule{
		Handler: orderHandler,
	}
}
