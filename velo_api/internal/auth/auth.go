package auth

import (
	"github.com/bwmarrin/snowflake"
	"go.uber.org/fx"
	"google.golang.org/grpc"
)

var AuthModule = fx.Module("auth",
	fx.Provide(
		NewSnowFlakeNode,
		NewAuthServiceServer,
		NewGRPCServer,
	),
	fx.Invoke(func(server *grpc.Server) {
		// Fx triggers this function to instantiate the server and start the lifecycle hooks!
	}),
)

func NewSnowFlakeNode() (*snowflake.Node, error) {
	return snowflake.NewNode(1)
}
