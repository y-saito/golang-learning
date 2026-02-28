package grpcapp

import (
	"fmt"
	"net"

	"golang-learning/internal/config"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// NewServer builds a gRPC server that serves the same use-cases as HTTP routes.
func NewServer(settings config.Settings) (*grpc.Server, net.Listener, error) {
	c, err := BuildContainer()
	if err != nil {
		return nil, nil, err
	}

	lis, err := net.Listen("tcp", ":"+settings.GRPCPort)
	if err != nil {
		return nil, nil, fmt.Errorf("listen grpc: %w", err)
	}

	s := grpc.NewServer()
	registerServices(s, c)
	reflection.Register(s)
	return s, lis, nil
}
