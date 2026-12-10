package auth

import (
	"context"
	"errors"
	"net/mail"
	"regexp"
	"strings"

	"github.com/bwmarrin/snowflake"
	"github.com/ghb-n/veloapp/veloapi/internal/auth/pb"
	"github.com/ghb-n/veloapp/veloapi/internal/config"
	"github.com/ghb-n/veloapp/veloapi/internal/validate"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// username must start and end with an alphanumeric character, may contain
// '.', '_' or '-' in between, and may not contain consecutive specials.
var usernameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{1,38}[A-Za-z0-9]$`)
var consecutiveSpecialsRe = regexp.MustCompile(`[._-]{2}`)
var hasUpperRe = regexp.MustCompile(`[A-Z]`)
var hasDigitRe = regexp.MustCompile(`[0-9]`)
var hasSymbolRe = regexp.MustCompile(`[^A-Za-z0-9]`)

// dummyHash is compared against when the email does not exist, so login
// timing does not reveal which emails are registered.
var dummyHash []byte

func init() {
	dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing-safety"), bcrypt.DefaultCost)
}

type AuthServiceServer struct {
	pb.UnimplementedAuthServiceServer
	db     *pgxpool.Pool
	node   *snowflake.Node
	cfg    *config.Config
	logger *zap.Logger
}

func NewAuthServiceServer(db *pgxpool.Pool, node *snowflake.Node, cfg *config.Config, logger *zap.Logger) *AuthServiceServer {
	return &AuthServiceServer{db: db, node: node, cfg: cfg, logger: logger}
}

func (s *AuthServiceServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	name := strings.TrimSpace(req.GetName())
	username := strings.TrimSpace(req.GetUsername())
	email := strings.TrimSpace(strings.ToLower(req.GetEmail()))
	password := req.GetPassword()

	if name == "" || len(name) > 255 {
		return nil, status.Error(codes.InvalidArgument, "name must be 1-255 characters")
	}
	if validate.HasControlChars(name, false) {
		return nil, status.Error(codes.InvalidArgument, "name contains invalid characters")
	}
	if !usernameRe.MatchString(username) || consecutiveSpecialsRe.MatchString(username) {
		return nil, status.Error(codes.InvalidArgument, "username must be 3-40 characters: start and end with a letter or digit, contain only letters, digits, '.', '_' or '-', no consecutive specials")
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || len(email) > 80 {
		return nil, status.Error(codes.InvalidArgument, "invalid email address")
	}
	if len(password) < 8 || len(password) > 72 {
		return nil, status.Error(codes.InvalidArgument, "password must be 8-72 characters")
	}
	if !hasUpperRe.MatchString(password) || !hasDigitRe.MatchString(password) || !hasSymbolRe.MatchString(password) {
		return nil, status.Error(codes.InvalidArgument, "password must include at least one uppercase letter, one digit and one symbol")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.cfg.BcryptCost)
	if err != nil {
		s.logger.Error("failed to hash password", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to hash password")
	}

	userID := s.node.Generate().Int64()
	_, err = s.db.Exec(ctx,
		"INSERT INTO users (user_id, name, username, email, password_hash) VALUES ($1, $2, $3, $4, $5)",
		userID, name, username, email, string(hash),
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			// Deliberately generic: do not reveal which of email/username is taken.
			return nil, status.Error(codes.AlreadyExists, "unable to create account with the provided details")
		}
		s.logger.Error("failed to create user", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to create user")
	}

	return &pb.RegisterResponse{Msg: "User successfully registered"}, nil
}

func (s *AuthServiceServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	email := strings.TrimSpace(strings.ToLower(req.GetEmail()))
	password := req.GetPassword()
	if email == "" || password == "" {
		return nil, status.Error(codes.InvalidArgument, "email and password are required")
	}

	var userID int64
	var storedHash string
	err := s.db.QueryRow(ctx,
		"SELECT user_id, password_hash FROM users WHERE email = $1", email,
	).Scan(&userID, &storedHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Run a dummy bcrypt comparison to keep timing uniform.
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
			return nil, status.Error(codes.Unauthenticated, "invalid email or password")
		}
		s.logger.Error("login failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "login failed")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password)); err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid email or password")
	}

	token, err := IssueAccessToken(s.cfg.JWTSecret, userID, s.cfg.JWTAccessTokenTTL)
	if err != nil {
		s.logger.Error("failed to issue token", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to issue token")
	}

	return &pb.LoginResponse{Token: token, UserId: userID}, nil
}
