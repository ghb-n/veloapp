package auth

import (
	"context"
	"fmt"

	"github.com/bwmarrin/snowflake"
	"github.com/ghb-n/veloapp/veloapi/internal/auth/pb"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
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

func (s *AuthServiceServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}
	userID := s.node.Generate().Int64()

	_, err = s.db.Exec(
		ctx,
		"INSERT INTO users (user_id, name, username, email, password_hash) VALUES ($1, $2, $3, $4, $5)",
		int(userID),
		req.GetName(),
		req.GetUsername(),
		req.GetEmail(),
		string(hashedPassword),
	)
	if err != nil {
		return nil, fmt.Errorf("An error occured while we tried to save your account. Try again later: %w", err)
	}

	return &pb.RegisterResponse{
		Msg: "User successfully registered",
	}, nil
}
