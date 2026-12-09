package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	dbgen "github.com/luponetn/onrun/internal/db/generated"
	"github.com/luponetn/onrun/internal/jwt"
)

var (
	ErrEmailAlreadyExists = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = jwt.ErrInvalidToken
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidInput       = errors.New("invalid input")
)

type Service interface {
	Register(ctx context.Context, req CreateUserRequest) (*AuthResponse, error)
	Login(ctx context.Context, req LoginUserRequest) (*AuthResponse, error)
	Refresh(ctx context.Context, refreshToken string) (*AuthResponse, error)
	GetCurrentUser(ctx context.Context, userID string) (*UserResponse, error)
}

type service struct {
	querier dbgen.Querier
	jwtMgr  *jwt.Manager
}

func NewService(q dbgen.Querier, jwtMgr *jwt.Manager) Service {
	return &service{
		querier: q,
		jwtMgr:  jwtMgr,
	}
}

func (s *service) Register(ctx context.Context, req CreateUserRequest) (*AuthResponse, error) {
	fullname := strings.TrimSpace(req.Fullname)
	email := normalizeEmail(req.Email)
	if fullname == "" || email == "" || req.Password == "" {
		return nil, ErrInvalidInput
	}

	hashed, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.querier.CreateUser(ctx, dbgen.CreateUserParams{
		Fullname:     fullname,
		Email:        email,
		PasswordHash: hashed,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrEmailAlreadyExists
		}
		return nil, fmt.Errorf("create user: %w", err)
	}

	return s.buildAuthResponse(toUserResponse(user))
}

func (s *service) Login(ctx context.Context, req LoginUserRequest) (*AuthResponse, error) {
	email := normalizeEmail(req.Email)
	if email == "" || req.Password == "" {
		return nil, ErrInvalidInput
	}

	user, err := s.querier.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("get user by email: %w", err)
	}

	if err := verifyPassword(user.PasswordHash, req.Password); err != nil {
		return nil, ErrInvalidCredentials
	}

	return s.buildAuthResponse(toUserResponse(user))
}

func (s *service) Refresh(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	claims, err := s.jwtMgr.VerifyRefreshToken(strings.TrimSpace(refreshToken))
	if err != nil {
		return nil, ErrInvalidToken
	}

	userID, err := parseUUID(claims.UserID)
	if err != nil {
		return nil, ErrInvalidToken
	}

	row, err := s.querier.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidToken
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return s.buildAuthResponse(rowToUserResponse(row))
}

func (s *service) GetCurrentUser(ctx context.Context, userID string) (*UserResponse, error) {
	uid, err := parseUUID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	row, err := s.querier.GetUserByID(ctx, uid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	resp := rowToUserResponse(row)
	return &resp, nil
}

func (s *service) buildAuthResponse(user UserResponse) (*AuthResponse, error) {
	accessToken, refreshToken, err := s.jwtMgr.GenerateTokenPair(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
	}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
