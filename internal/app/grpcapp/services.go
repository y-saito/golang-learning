package grpcapp

import (
	"context"
	"errors"

	"golang-learning/internal/domain/order"
	"golang-learning/internal/domain/product"
	"golang-learning/internal/domain/user"
	learningv1 "golang-learning/internal/gen/learning/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type userServiceServer struct {
	learningv1.UnimplementedUserServiceServer
	userSvc interface {
		CreateUser(context.Context, string, string) (*user.User, error)
		GetUser(context.Context, string) (*user.User, error)
	}
}

func (s *userServiceServer) CreateUser(ctx context.Context, req *learningv1.CreateUserRequest) (*learningv1.User, error) {
	u, err := s.userSvc.CreateUser(ctx, req.GetId(), req.GetName())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}
	return &learningv1.User{Id: u.ID, Name: u.Name}, nil
}

func (s *userServiceServer) GetUser(ctx context.Context, req *learningv1.GetUserRequest) (*learningv1.User, error) {
	u, err := s.userSvc.GetUser(ctx, req.GetId())
	if err != nil {
		switch {
		case errors.Is(err, user.ErrUserNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		default:
			return nil, status.Error(codes.Internal, "internal server error")
		}
	}
	return &learningv1.User{Id: u.ID, Name: u.Name}, nil
}

type productServiceServer struct {
	learningv1.UnimplementedProductServiceServer
	productSvc interface {
		CreateProduct(context.Context, string, string, int64) (*product.Product, error)
		GetProduct(context.Context, string) (*product.Product, error)
	}
}

func (s *productServiceServer) CreateProduct(ctx context.Context, req *learningv1.CreateProductRequest) (*learningv1.Product, error) {
	p, err := s.productSvc.CreateProduct(ctx, req.GetId(), req.GetName(), req.GetPriceJpy())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}
	return &learningv1.Product{Id: p.ID, Name: p.Name, PriceJpy: p.PriceJPY}, nil
}

func (s *productServiceServer) GetProduct(ctx context.Context, req *learningv1.GetProductRequest) (*learningv1.Product, error) {
	p, err := s.productSvc.GetProduct(ctx, req.GetId())
	if err != nil {
		switch {
		case errors.Is(err, product.ErrProductNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		default:
			return nil, status.Error(codes.Internal, "internal server error")
		}
	}
	return &learningv1.Product{Id: p.ID, Name: p.Name, PriceJpy: p.PriceJPY}, nil
}

type orderServiceServer struct {
	learningv1.UnimplementedOrderServiceServer
	orderSvc interface {
		CreateOrder(context.Context, string, string, int64) (*order.Order, error)
		GetOrder(context.Context, string) (*order.Order, error)
	}
}

func (s *orderServiceServer) CreateOrder(ctx context.Context, req *learningv1.CreateOrderRequest) (*learningv1.Order, error) {
	o, err := s.orderSvc.CreateOrder(ctx, req.GetId(), req.GetUserId(), req.GetAmountJpy())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}
	return &learningv1.Order{
		Id:        o.ID,
		UserId:    o.UserID,
		AmountJpy: o.AmountJPY,
		CreatedAt: timestamppb.New(o.CreatedAt),
	}, nil
}

func (s *orderServiceServer) GetOrder(ctx context.Context, req *learningv1.GetOrderRequest) (*learningv1.Order, error) {
	o, err := s.orderSvc.GetOrder(ctx, req.GetId())
	if err != nil {
		switch {
		case errors.Is(err, order.ErrOrderNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		default:
			return nil, status.Error(codes.Internal, "internal server error")
		}
	}
	return &learningv1.Order{
		Id:        o.ID,
		UserId:    o.UserID,
		AmountJpy: o.AmountJPY,
		CreatedAt: timestamppb.New(o.CreatedAt),
	}, nil
}

func registerServices(s *grpc.Server, c *Container) {
	learningv1.RegisterUserServiceServer(s, &userServiceServer{userSvc: c.UserService})
	learningv1.RegisterProductServiceServer(s, &productServiceServer{productSvc: c.ProductService})
	learningv1.RegisterOrderServiceServer(s, &orderServiceServer{orderSvc: c.OrderService})
}
