package auth

import (
	"context"
	"fmt"
	"net"

	"github.com/ghb-n/veloapp/veloapi/internal/auth/pb"
	"go.uber.org/fx"
	"google.golang.org/grpc"
)

type ServerParams struct {
	fx.In
	Lifecycle   fx.Lifecycle
	AuthService *AuthServiceServer
}

func NewGRPCServer(p ServerParams) *grpc.Server {
	grpcServer := grpc.NewServer()

	// Register your auth service with the gRPC server
	pb.RegisterAuthServiceServer(grpcServer, p.AuthService)

	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			listener, err := net.Listen("tcp", ":50051")
			if err != nil {
				return fmt.Errorf("failed to listen on port 50051: %w", err)
			}

			go func() {
				fmt.Println("gRPC server running on :50051")
				if err := grpcServer.Serve(listener); err != nil {
					fmt.Printf("gRPC server error: %v\n", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			fmt.Println("Shutting down gRPC server...")
			grpcServer.GracefulStop()
			return nil
		},
	})

	return grpcServer
}
