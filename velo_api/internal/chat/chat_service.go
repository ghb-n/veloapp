package chat

import (
	"context"

	"github.com/bwmarrin/snowflake"
	"github.com/ghb-n/veloapp/veloapi/internal/chat/pb"
	"github.com/jackc/pgx/v5"
)

type ChatServiceServer struct {
	pb.UnimplementedChatServiceServer
	db   *pgx.Conn
	node *snowflake.Node
}

func NewChatServiceServer(db *pgx.Conn, node *snowflake.Node) *ChatServiceServer {
	return &ChatServiceServer{
		db:   db,
		node: node,
	}
}

func (s *ChatServiceServer) CreateRoom(ctx context.Context, req *pb.CreateRoomRequest) *pb.CreateRoomResponse {
}
