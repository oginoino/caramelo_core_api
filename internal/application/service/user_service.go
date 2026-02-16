package service

import (
	"context"
	"errors"

	"fmt"

	"caramelo_core_api/internal/domain/shared"
	"caramelo_core_api/internal/domain/user"
	"caramelo_core_api/internal/pkg/auth"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	ErrUserAlreadyExists = errors.New("user with this email already exists")
	ErrUserNotFound      = errors.New("user not found")
)

type UserService struct {
	repo         user.Repository
	tokenService *auth.TokenService
}

func NewUserService(repo user.Repository, tokenService *auth.TokenService) *UserService {
	return &UserService{
		repo:         repo,
		tokenService: tokenService,
	}
}

// RegisterRequest DTO
type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

// RegisterResponse DTO
type RegisterResponse struct {
	User         *user.User `json:"user"`
	AccessToken  string     `json:"access_token"`
	RefreshToken string     `json:"refresh_token"`
}

type MeResponse struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (s *UserService) Register(ctx context.Context, req RegisterRequest) (*RegisterResponse, error) {
	// 1. Check if user exists
	existingUser, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("checking existing user: %w", err)
	}
	if existingUser != nil {
		return nil, ErrUserAlreadyExists
	}

	// 2. Create User Entity
	userID := primitive.NewObjectID().Hex()
	newUser, err := user.NewUser(userID, req.Name, shared.Email(req.Email), req.Password, user.UserRoleUser)
	if err != nil {
		return nil, fmt.Errorf("creating user entity: %w", err)
	}

	// 3. Save to Repository
	if err := s.repo.Create(ctx, newUser); err != nil {
		return nil, fmt.Errorf("saving user to repository: %w", err)
	}

	// 4. Generate Tokens
	accessToken, err := s.tokenService.GenerateAccessToken(newUser)
	if err != nil {
		return nil, fmt.Errorf("generating access token: %w", err)
	}

	refreshToken, err := s.tokenService.GenerateRefreshToken(newUser)
	if err != nil {
		return nil, fmt.Errorf("generating refresh token: %w", err)
	}

	return &RegisterResponse{
		User:         newUser,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *UserService) GetMe(ctx context.Context, userID string) (*MeResponse, error) {
	if userID == "" {
		return nil, fmt.Errorf("userID is required")
	}

	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("finding user by id: %w", err)
	}
	if u == nil || u.IsDeleted {
		return nil, ErrUserNotFound
	}

	return &MeResponse{
		Name:  u.Name,
		Email: string(u.Email),
	}, nil
}
