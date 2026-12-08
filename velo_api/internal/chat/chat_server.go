package chat

import (
	"github.com/ghb-n/veloapp/veloapi/internal/chat/pb"
	"go.uber.org/fx"
	"google.golang.org/grpc"
)

type ServerParams struct {
	fx.In
	Lifecycle   fx.Lifecycle
	ChatService *ChatServiceServer
}

func NewGRPCServer(p ServerParams) *grpc.Server {
	grpcServer := grpc.NewServer()

	pb.Create
}
