package chat

import (
	"context"
	"fmt"
	"strings"

	"github.com/bwmarrin/snowflake"
	"github.com/ghb-n/veloapp/veloapi/internal/auth"
	"github.com/ghb-n/veloapp/veloapi/internal/chat/pb"
	"github.com/ghb-n/veloapp/veloapi/internal/validate"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var validRoomTypes = map[string]bool{"private": true, "group": true}
var validRoomPrivacy = map[string]bool{"private": true, "public": true}

type ChatServiceServer struct {
	pb.UnimplementedChatServiceServer
	db     *pgxpool.Pool
	node   *snowflake.Node
	logger *zap.Logger
}

func NewChatServiceServer(db *pgxpool.Pool, node *snowflake.Node, logger *zap.Logger) *ChatServiceServer {
	return &ChatServiceServer{db: db, node: node, logger: logger}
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
	if validate.HasControlChars(roomName, false) {
		return nil, status.Error(codes.InvalidArgument, "room_name contains invalid characters")
	}
	roomAvatar := strings.TrimSpace(req.GetRoomAvatar())
	if len(roomAvatar) > 255 {
		return nil, status.Error(codes.InvalidArgument, "room_avatar must be at most 255 characters")
	}
	if validate.HasControlChars(roomAvatar, false) {
		return nil, status.Error(codes.InvalidArgument, "room_avatar contains invalid characters")
	}
	roomDesc := strings.TrimSpace(req.GetRoomDesc())
	if len(roomDesc) > 2000 {
		return nil, status.Error(codes.InvalidArgument, "room_desc must be at most 2000 characters")
	}
	if validate.HasControlChars(roomDesc, false) {
		return nil, status.Error(codes.InvalidArgument, "room_desc contains invalid characters")
	}

	memberSet := map[int64]struct{}{}
	for _, id := range req.GetMemberIds() {
		if id <= 0 {
			return nil, status.Error(codes.InvalidArgument, "member_ids must be positive user IDs")
		}
		if id == ownerID {
			continue
		}
		memberSet[id] = struct{}{}
	}
	memberIDs := make([]int64, 0, len(memberSet))
	for id := range memberSet {
		memberIDs = append(memberIDs, id)
	}

	if len(memberIDs) > 0 {
		rows, err := s.db.Query(ctx, "SELECT user_id FROM users WHERE user_id = ANY($1)", memberIDs)
		if err != nil {
			s.logger.Error("failed to validate member ids", zap.Error(err))
			return nil, status.Error(codes.Internal, "failed to validate member ids")
		}
		existing := 0
		for rows.Next() {
			existing++
		}
		rows.Close()
		if existing != len(memberIDs) {
			return nil, status.Error(codes.InvalidArgument, "one or more member user ids do not exist")
		}
	}

	name, avatar, desc := nullableString(roomName), nullableString(roomAvatar), nullableString(roomDesc)

	chatID := s.node.Generate().Int64()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		s.logger.Error("failed to begin transaction", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to begin transaction")
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO chatrooms (chat_id, room_owner, room_type, room_privacy, room_name, room_avatar, room_desc)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		chatID, ownerID, roomType, roomPrivacy, name, avatar, desc,
	)
	if err != nil {
		s.logger.Error("failed to create room", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to create room")
	}

	if _, err = tx.Exec(ctx,
		"INSERT INTO room_members (room_id, user_id, role) VALUES ($1, $2, 'owner')",
		chatID, ownerID,
	); err != nil {
		s.logger.Error("failed to add room owner", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to add room owner")
	}
	for _, id := range memberIDs {
		if _, err = tx.Exec(ctx,
			"INSERT INTO room_members (room_id, user_id, role) VALUES ($1, $2, 'member')",
			chatID, id,
		); err != nil {
			s.logger.Error("failed to add room member", zap.Error(err))
			return nil, status.Error(codes.Internal, "failed to add room member")
		}
	}
	if err := tx.Commit(ctx); err != nil {
		s.logger.Error("failed to create room", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to create room")
	}

	return &pb.CreateRoomResponse{Msg: fmt.Sprintf("room %d created", chatID), RoomId: chatID}, nil
}

func (s *ChatServiceServer) ListRooms(ctx context.Context, req *pb.ListRoomsRequest) (*pb.ListRoomsResponse, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing authenticated user")
	}

	rows, err := s.db.Query(ctx, `
		SELECT r.chat_id, r.room_owner, r.room_type::text, r.room_privacy::text,
		       COALESCE(r.room_name, ''), COALESCE(r.room_avatar, ''), COALESCE(r.room_desc, ''),
		       EXTRACT(EPOCH FROM r.created_at)::BIGINT,
		       (SELECT COUNT(*) FROM room_members m2 WHERE m2.room_id = r.chat_id)
		FROM chatrooms r
		JOIN room_members m ON m.room_id = r.chat_id AND m.user_id = $1
		ORDER BY r.chat_id DESC`, userID)
	if err != nil {
		s.logger.Error("failed to list rooms", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to list rooms")
	}
	defer rows.Close()

	resp := &pb.ListRoomsResponse{}
	for rows.Next() {
		var room pb.Room
		if err := rows.Scan(&room.ChatId, &room.OwnerId, &room.RoomType, &room.RoomPrivacy,
			&room.RoomName, &room.RoomAvatar, &room.RoomDesc, &room.CreatedAt, &room.MemberCount); err != nil {
			s.logger.Error("failed to read rooms", zap.Error(err))
			return nil, status.Error(codes.Internal, "failed to read rooms")
		}
		resp.Rooms = append(resp.Rooms, &room)
	}
	return resp, nil
}

func (s *ChatServiceServer) GetRoomMembers(ctx context.Context, req *pb.GetRoomMembersRequest) (*pb.GetRoomMembersResponse, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing authenticated user")
	}
	if req.GetRoomId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "room_id must be positive")
	}
	if err := s.requireMembership(ctx, req.GetRoomId(), userID); err != nil {
		return nil, err
	}

	rows, err := s.db.Query(ctx, `
		SELECT u.user_id, u.username, u.name, m.role
		FROM room_members m JOIN users u ON u.user_id = m.user_id
		WHERE m.room_id = $1
		ORDER BY m.role = 'owner' DESC, u.username ASC`, req.GetRoomId())
	if err != nil {
		s.logger.Error("failed to load members", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to load members")
	}
	defer rows.Close()

	resp := &pb.GetRoomMembersResponse{}
	for rows.Next() {
		m := &pb.RoomMember{}
		if err := rows.Scan(&m.UserId, &m.Username, &m.Name, &m.Role); err != nil {
			s.logger.Error("failed to read members", zap.Error(err))
			return nil, status.Error(codes.Internal, "failed to read members")
		}
		resp.Members = append(resp.Members, m)
	}
	return resp, nil
}

func (s *ChatServiceServer) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {
	senderID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing authenticated user")
	}
	content := strings.TrimSpace(req.GetContent())
	if content == "" || len(content) > 4000 {
		return nil, status.Error(codes.InvalidArgument, "content must be 1-4000 characters")
	}
	// Allow newlines (multi-line messages) but reject other control characters.
	if validate.HasControlChars(content, true) {
		return nil, status.Error(codes.InvalidArgument, "content contains invalid characters")
	}
	if req.GetRoomId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "room_id must be positive")
	}
	if err := s.requireMembership(ctx, req.GetRoomId(), senderID); err != nil {
		return nil, err
	}

	messageID := s.node.Generate().Int64()
	var createdUnix int64
	err := s.db.QueryRow(ctx,
		`INSERT INTO messages (message_id, room_id, sender_id, content) VALUES ($1, $2, $3, $4)
		 RETURNING EXTRACT(EPOCH FROM created_at)::BIGINT`,
		messageID, req.GetRoomId(), senderID, content,
	).Scan(&createdUnix)
	if err != nil {
		s.logger.Error("failed to store message", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to store message")
	}

	return &pb.SendMessageResponse{Message: &pb.Message{
		MessageId: messageID,
		RoomId:    req.GetRoomId(),
		SenderId:  senderID,
		Content:   content,
		CreatedAt: createdUnix,
	}}, nil
}

func (s *ChatServiceServer) GetMessages(ctx context.Context, req *pb.GetMessagesRequest) (*pb.GetMessagesResponse, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing authenticated user")
	}
	if req.GetRoomId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "room_id must be positive")
	}
	if err := s.requireMembership(ctx, req.GetRoomId(), userID); err != nil {
		return nil, err
	}

	limit := req.GetLimit()
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	beforeID := req.GetBeforeId()

	var rows pgx.Rows
	var err error
	if beforeID > 0 {
		rows, err = s.db.Query(ctx, `
			SELECT message_id, room_id, sender_id, content, EXTRACT(EPOCH FROM created_at)::BIGINT
			FROM messages WHERE room_id = $1 AND message_id < $2
			ORDER BY message_id DESC LIMIT $3`, req.GetRoomId(), beforeID, limit)
	} else {
		rows, err = s.db.Query(ctx, `
			SELECT message_id, room_id, sender_id, content, EXTRACT(EPOCH FROM created_at)::BIGINT
			FROM messages WHERE room_id = $1
			ORDER BY message_id DESC LIMIT $2`, req.GetRoomId(), limit)
	}
	if err != nil {
		s.logger.Error("failed to load messages", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to load messages")
	}
	defer rows.Close()

	messages := []*pb.Message{}
	for rows.Next() {
		m := &pb.Message{}
		if err := rows.Scan(&m.MessageId, &m.RoomId, &m.SenderId, &m.Content, &m.CreatedAt); err != nil {
			s.logger.Error("failed to read messages", zap.Error(err))
			return nil, status.Error(codes.Internal, "failed to read messages")
		}
		messages = append(messages, m)
	}
	// Reverse into ascending chronological order.
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return &pb.GetMessagesResponse{Messages: messages}, nil
}

func (s *ChatServiceServer) requireMembership(ctx context.Context, roomID, userID int64) error {
	var exists bool
	err := s.db.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM room_members WHERE room_id = $1 AND user_id = $2)",
		roomID, userID,
	).Scan(&exists)
	if err != nil {
		s.logger.Error("failed to check room membership", zap.Error(err))
		return status.Error(codes.Internal, "failed to check room membership")
	}
	if !exists {
		// Deliberately indistinguishable from "no such room".
		return status.Error(codes.NotFound, "room not found")
	}
	return nil
}

func nullableString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
