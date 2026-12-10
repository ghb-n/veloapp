package chat

import (
	"context"
	"fmt"
	"strings"

	"github.com/bwmarrin/snowflake"
	"github.com/ghb-n/veloapp/veloapi/internal/auth"
	"github.com/ghb-n/veloapp/veloapi/internal/chat/pb"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	validRoomTypes    = map[string]bool{"private": true, "group": true}
	validRoomPrivacy  = map[string]bool{"private": true, "public": true}
)

type ChatServiceServer struct {
	pb.UnimplementedChatServiceServer
	db   *pgxpool.Pool
	node *snowflake.Node
}

func NewChatServiceServer(db *pgxpool.Pool, node *snowflake.Node) *ChatServiceServer {
	return &ChatServiceServer{db: db, node: node}
}

func (s *ChatServiceServer) CreateRoom(ctx context.Context, req *pb.CreateRoomRequest) (*pb.CreateRoomResponse, error) {
	ownerID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing authenticated user")
	}

	roomType := strings.TrimSpace(req.GetRoomType())
	if roomType == "" {
		roomType = "group"
	}
	if !validRoomTypes[roomType] {
		return nil, status.Error(codes.InvalidArgument, "room_type must be 'private' or 'group'")
	}

	roomPrivacy := strings.TrimSpace(req.GetRoomPrivacy())
	if roomPrivacy == "" {
		roomPrivacy = "private"
	}
	if !validRoomPrivacy[roomPrivacy] {
		return nil, status.Error(codes.InvalidArgument, "room_privacy must be 'private' or 'public'")
	}

	roomName := strings.TrimSpace(req.GetRoomName())
	if len(roomName) > 30 {
		return nil, status.Error(codes.InvalidArgument, "room_name must be at most 30 characters")
	}
	roomAvatar := strings.TrimSpace(req.GetRoomAvatar())
	if len(roomAvatar) > 255 {
		return nil, status.Error(codes.InvalidArgument, "room_avatar must be at most 255 characters")
	}
	roomDesc := strings.TrimSpace(req.GetRoomDesc())
	if len(roomDesc) > 2000 {
		return nil, status.Error(codes.InvalidArgument, "room_desc must be at most 2000 characters")
	}

	chatID := s.node.Generate().Int64()

	var name, avatar, desc interface{}
	if roomName != "" {
		name = roomName
	}
	if roomAvatar != "" {
		avatar = roomAvatar
	}
	if roomDesc != "" {
		desc = roomDesc
	}

	_, err := s.db.Exec(ctx,
		`INSERT INTO chatrooms (chat_id, room_owner, room_type, room_privacy, room_name, room_avatar, room_desc)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		chatID, ownerID, roomType, roomPrivacy, name, avatar, desc,
	)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to create room")
	}

	return &pb.CreateRoomResponse{Msg: fmt.Sprintf("room %d created", chatID)}, nil
}
