package grpcapp

import (
	"golang-learning/internal/domain/user"
	"golang-learning/internal/repository/memory"
	"golang-learning/internal/service"
)

// Container holds use-case services for gRPC adapters.
type Container struct {
	UserService    *service.UserService
	ProductService *service.ProductService
	OrderService   *service.OrderService
}

// BuildContainer wires repositories and services for gRPC.
func BuildContainer() (*Container, error) {
	userRepo := memory.NewUserRepository(nil)
	productRepo := memory.NewProductRepository(nil)
	orderRepo := memory.NewOrderRepository(nil)

	seedUser, err := user.New("u-1", "Taro")
	if err != nil {
		return nil, err
	}
	type seeder interface {
		Seed(u *user.User)
	}
	if s, ok := any(userRepo).(seeder); ok {
		s.Seed(seedUser)
	}

	return &Container{
		UserService:    service.NewUserService(userRepo),
		ProductService: service.NewProductService(productRepo),
		OrderService:   service.NewOrderService(orderRepo),
	}, nil
}
