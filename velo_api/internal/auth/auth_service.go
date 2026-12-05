package auth

import (
	"context"
	"fmt"

	"github.com/bwmarrin/snowflake"
	"github.com/ghb-n/veloapp/veloapi/internal/auth/pb"
	"github.com/jackc/pgx/v5"
)

type AuthServiceServer struct {
	pb.UnimplementedAuthServiceServer
	db   *pgx.Conn
	node *snowflake.Node
}

func NewAuthServiceServer(db *pgx.Conn, node *snowflake.Node) *AuthServiceServer {
	return &AuthServiceServer{
		db:   db,
		node: node,
	}
}

// Login implements pb.AuthServiceServer using the generated types
func (s *AuthServiceServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	// Use the safe getter methods generated in auth.pb.go
	userID := s.node.Generate().Int64()

	var storedEmail string
	err := s.db.QueryRow(ctx, "SELECT email FROM users WHERE email = $1", req.GetEmail()).Scan(&storedEmail)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials: %w", err)
	}

	return &pb.LoginResponse{
		Token:  "sample-jwt-token",
		UserId: userID,
	}, nil
}
