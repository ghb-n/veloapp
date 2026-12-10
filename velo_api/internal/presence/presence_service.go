package presence

import (
	"context"
	"time"

	"github.com/ghb-n/veloapp/veloapi/internal/auth"
	"github.com/ghb-n/veloapp/veloapi/internal/presence/pb"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// onlineWindow is how long after the last heartbeat a user counts as online.
const onlineWindow = 60 * time.Second

const maxPresenceQuery = 200

type PresenceServiceServer struct {
	pb.UnimplementedPresenceServiceServer
	db     *pgxpool.Pool
	logger *zap.Logger
}

func NewPresenceServiceServer(db *pgxpool.Pool, logger *zap.Logger) *PresenceServiceServer {
	return &PresenceServiceServer{db: db, logger: logger}
}

func (s *PresenceServiceServer) Heartbeat(ctx context.Context, req *pb.HeartbeatRequest) (*pb.HeartbeatResponse, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing authenticated user")
	}

	var lastSeen int64
	err := s.db.QueryRow(ctx,
		`UPDATE users SET last_seen_at = CURRENT_TIMESTAMP WHERE user_id = $1
		 RETURNING EXTRACT(EPOCH FROM last_seen_at)::BIGINT`, userID,
	).Scan(&lastSeen)
	if err != nil {
		s.logger.Error("presence heartbeat failed", zap.Int64("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to record heartbeat")
	}
	return &pb.HeartbeatResponse{LastSeenAt: lastSeen}, nil
}

func (s *PresenceServiceServer) GetPresence(ctx context.Context, req *pb.GetPresenceRequest) (*pb.GetPresenceResponse, error) {
	if _, ok := auth.UserIDFromContext(ctx); !ok {
		return nil, status.Error(codes.Unauthenticated, "missing authenticated user")
	}

	seen := make(map[int64]struct{}, len(req.GetUserIds()))
	ids := make([]int64, 0, len(req.GetUserIds()))
	for _, id := range req.GetUserIds() {
		if id <= 0 {
			return nil, status.Error(codes.InvalidArgument, "user_ids must be positive user IDs")
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, status.Error(codes.InvalidArgument, "user_ids must not be empty")
	}
	if len(ids) > maxPresenceQuery {
		return nil, status.Error(codes.InvalidArgument, "user_ids limited to 200 entries")
	}

	rows, err := s.db.Query(ctx,
		`SELECT user_id, COALESCE(EXTRACT(EPOCH FROM last_seen_at)::BIGINT, 0)
		 FROM users WHERE user_id = ANY($1)`, ids)
	if err != nil {
		s.logger.Error("presence lookup failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to load presence")
	}
	defer rows.Close()

	lastSeen := make(map[int64]int64, len(ids))
	for rows.Next() {
		var id, ts int64
		if err := rows.Scan(&id, &ts); err != nil {
			s.logger.Error("presence row scan failed", zap.Error(err))
			return nil, status.Error(codes.Internal, "failed to read presence")
		}
		lastSeen[id] = ts
	}
	if err := rows.Err(); err != nil {
		s.logger.Error("presence rows iteration failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to read presence")
	}

	now := time.Now().Unix()
	window := int64(onlineWindow / time.Second)
	resp := &pb.GetPresenceResponse{Presence: make([]*pb.UserPresence, 0, len(ids))}
	for _, id := range ids {
		ls := lastSeen[id]
		resp.Presence = append(resp.Presence, &pb.UserPresence{
			UserId:     id,
			Online:     ls > 0 && now-ls <= window,
			LastSeenAt: ls,
		})
	}
	return resp, nil
}
