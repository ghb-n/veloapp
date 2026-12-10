package server

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/ghb-n/veloapp/veloapi/internal/auth"
	authpb "github.com/ghb-n/veloapp/veloapi/internal/auth/pb"
	"github.com/ghb-n/veloapp/veloapi/internal/chat"
	chatpb "github.com/ghb-n/veloapp/veloapi/internal/chat/pb"
	"github.com/ghb-n/veloapp/veloapi/internal/config"
	"github.com/ghb-n/veloapp/veloapi/internal/middleware"
	"github.com/ghb-n/veloapp/veloapi/internal/presence"
	presencepb "github.com/ghb-n/veloapp/veloapi/internal/presence/pb"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

var ServerModule = fx.Module("server",
	fx.Provide(newGRPCServer),
	fx.Invoke(start),
)

func newGRPCServer(cfg *config.Config, logger *zap.Logger, authSvc *auth.AuthServiceServer, chatSvc *chat.ChatServiceServer, presenceSvc *presence.PresenceServiceServer) *grpc.Server {
	srv := grpc.NewServer(grpc.ChainUnaryInterceptor(
		middleware.UnaryServerLoggingInterceptor(logger),
		auth.UnaryAuthInterceptor(cfg.JWTSecret),
	))

	authpb.RegisterAuthServiceServer(srv, authSvc)
	chatpb.RegisterChatServiceServer(srv, chatSvc)
	presencepb.RegisterPresenceServiceServer(srv, presenceSvc)

	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(srv, healthServer)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus("auth.AuthService", healthpb.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus("chat.ChatService", healthpb.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus("presence.PresenceService", healthpb.HealthCheckResponse_SERVING)

	reflection.Register(srv)

	return srv
}

type startParams struct {
	fx.In

	Lifecycle fx.Lifecycle
	Server    *grpc.Server
	Config    *config.Config
	Logger    *zap.Logger
}

func start(p startParams) {
	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			lis, err := net.Listen("tcp", ":"+p.Config.Port)
			if err != nil {
				return fmt.Errorf("failed to listen on port %s: %w", p.Config.Port, err)
			}
			go func() {
				p.Logger.Info("gRPC server listening", zap.String("addr", lis.Addr().String()))
				if err := p.Server.Serve(lis); err != nil {
					p.Logger.Error("gRPC server stopped with error", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			p.Logger.Info("shutting down gRPC server")
			stopped := make(chan struct{})
			go func() {
				p.Server.GracefulStop()
				close(stopped)
			}()
			select {
			case <-stopped:
				return nil
			case <-time.After(10 * time.Second):
				p.Server.Stop()
				return nil
			case <-ctx.Done():
				p.Server.Stop()
				return ctx.Err()
			}
		},
	})
}
