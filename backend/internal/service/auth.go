package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	artistpkg "github.com/jartiststore/backend/internal/domain/artist"
	"github.com/jartiststore/backend/internal/middleware"
	"github.com/jartiststore/backend/internal/repository/postgres"
)

// AuthService handles authentication operations
type AuthService struct {
	artistRepo *postgres.ArtistRepository
	auth      *middleware.Auth
}

// NewAuthService creates a new auth service
func NewAuthService(artistRepo *postgres.ArtistRepository, auth *middleware.Auth) *AuthService {
	return &AuthService{
		artistRepo: artistRepo,
		auth:       auth,
	}
}

// RegisterRequest represents a registration request
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name" binding:"required"`
}

// RegisterResponse represents a successful registration
type RegisterResponse struct {
	User  *artistpkg.Artist `json:"user"`
	Token string             `json:"token"`
}

// Register creates a new artist account
func (s *AuthService) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	// Check if email already exists
	existing, err := s.artistRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("check email: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("email already registered")
	}

	// Hash password (in production, use bcrypt)
	hashedPassword, err := HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	// Generate slug
	baseSlug := postgres.GenerateSlug(req.Name)
	slug := baseSlug

	// Ensure slug is unique
	for i := 1; ; i++ {
		exists, err := s.artistRepo.SlugExists(ctx, slug)
		if err != nil {
			return nil, fmt.Errorf("check slug: %w", err)
		}
		if !exists {
			break
		}
		slug = fmt.Sprintf("%s-%d", baseSlug, i)
	}

	// Create artist
	a := &artistpkg.Artist{
		ID:             uuid.New(),
		Slug:           slug,
		Email:          req.Email,
		PasswordHash:   hashedPassword,
		Name:           req.Name,
		SourceLanguage: "en",
		PodProvider:    artistpkg.PodProviderPrintful,
		PayoutCurrency: "JPY",
		Status:         artistpkg.ArtistStatusActive,
	}

	if err := s.artistRepo.Create(ctx, a); err != nil {
		return nil, fmt.Errorf("create artist: %w", err)
	}

	// Generate token
	token, err := s.auth.GenerateToken(a.ID.String(), a.Email, "artist", 24*time.Hour*7)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &RegisterResponse{
		User:      a,
		Token:     token,
	}, nil
}

// LoginRequest represents a login request
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse represents a successful login
type LoginResponse struct {
	User  *artistpkg.Artist `json:"user"`
	Token string             `json:"token"`
}

// Login authenticates an artist
func (s *AuthService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// Get artist by email
	a, err := s.artistRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("get artist: %w", err)
	}
	if a == nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Verify password
	if !VerifyPassword(req.Password, a.PasswordHash) {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if artist is active
	if a.Status != artistpkg.ArtistStatusActive {
		return nil, fmt.Errorf("account is not active")
	}

	// Generate token
	token, err := s.auth.GenerateToken(a.ID.String(), a.Email, "artist", 24*time.Hour*7)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &LoginResponse{
		User:  a,
		Token: token,
	}, nil
}

// RefreshTokenResponse represents a token refresh response
type RefreshTokenResponse struct {
	Token string `json:"token"`
}

// RefreshToken refreshes a JWT token
func (s *AuthService) RefreshToken(ctx context.Context, userID string) (*RefreshTokenResponse, error) {
	// Get artist
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user id")
	}

	a, err := s.artistRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get artist: %w", err)
	}
	if a == nil {
		return nil, fmt.Errorf("user not found")
	}

	// Generate new token
	token, err := s.auth.GenerateToken(a.ID.String(), a.Email, "artist", 24*time.Hour*7)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &RefreshTokenResponse{
		Token: token,
	}, nil
}

// GetArtistByID retrieves an artist by ID (for authenticated requests)
func (s *AuthService) GetArtistByID(ctx context.Context, id uuid.UUID) (*artistpkg.Artist, error) {
	return s.artistRepo.GetByID(ctx, id)
}