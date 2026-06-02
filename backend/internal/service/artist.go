package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	artistpkg "github.com/jartiststore/backend/internal/domain/artist"
	"github.com/jartiststore/backend/internal/repository/postgres"
)

// ArtistService handles artist business logic
type ArtistService struct {
	repo *postgres.ArtistRepository
}

// NewArtistService creates a new artist service
func NewArtistService(repo *postgres.ArtistRepository) *ArtistService {
	return &ArtistService{repo: repo}
}

// GetByID retrieves an artist by ID
func (s *ArtistService) GetByID(ctx context.Context, id uuid.UUID) (*artistpkg.Artist, error) {
	return s.repo.GetByID(ctx, id)
}

// GetBySlug retrieves an artist by slug
func (s *ArtistService) GetBySlug(ctx context.Context, slug string) (*artistpkg.Artist, error) {
	return s.repo.GetBySlug(ctx, slug)
}

// GetByEmail retrieves an artist by email
func (s *ArtistService) GetByEmail(ctx context.Context, email string) (*artistpkg.Artist, error) {
	return s.repo.GetByEmail(ctx, email)
}

// List retrieves all active artists
func (s *ArtistService) List(ctx context.Context, limit, offset int) ([]*artistpkg.Artist, error) {
	artists, _, err := s.repo.List(ctx, limit, offset)
	return artists, err
}

// UpdateProfileRequest represents profile update request
type UpdateProfileRequest struct {
	Name                  *string `json:"name,omitempty"`
	Bio                   *string `json:"bio,omitempty"`
	BannerURL             *string `json:"bannerUrl,omitempty"`
	SocialLinks           *string `json:"socialLinks,omitempty"`
	FeaturedTrackURL      *string `json:"featuredTrackUrl,omitempty"`
	FeaturedTrackPlatform *string `json:"featuredTrackPlatform,omitempty"`
	MusicPlatformLinks    *string `json:"musicPlatformLinks,omitempty"`
}

// UpdateProfile updates an artist's profile
func (s *ArtistService) UpdateProfile(ctx context.Context, id uuid.UUID, req *UpdateProfileRequest) (*artistpkg.Artist, error) {
	a, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, fmt.Errorf("artist not found")
	}

	if req.Name != nil {
		a.Name = *req.Name
	}
	if req.Bio != nil {
		a.Bio = req.Bio
	}
	if req.BannerURL != nil {
		a.BannerURL = req.BannerURL
	}
	if req.SocialLinks != nil {
		a.SocialLinks = json.RawMessage(*req.SocialLinks)
	}
	if req.FeaturedTrackURL != nil {
		a.FeaturedTrackURL = req.FeaturedTrackURL
	}
	if req.FeaturedTrackPlatform != nil {
		a.FeaturedTrackPlatform = req.FeaturedTrackPlatform
	}
	if req.MusicPlatformLinks != nil {
		a.MusicPlatformLinks = json.RawMessage(*req.MusicPlatformLinks)
	}

	if err := s.repo.Update(ctx, a); err != nil {
		return nil, err
	}

	return a, nil
}