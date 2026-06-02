package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Artist struct {
	ID                      uuid.UUID       `json:"id"`
	Slug                    string          `json:"slug"`
	Email                   string          `json:"email"`
	PasswordHash            string          `json:"-"`
	Name                    string          `json:"name"`
	Bio                     *string         `json:"bio,omitempty"`
	BannerURL               *string         `json:"bannerUrl,omitempty"`
	SocialLinks             json.RawMessage `json:"socialLinks,omitempty"`
	FeaturedTrackURL        *string         `json:"featuredTrackUrl,omitempty"` // Spotify/YouTube embed URL
	FeaturedTrackPlatform   *string         `json:"featuredTrackPlatform,omitempty"` // "spotify" or "youtube"
	MusicPlatformLinks      json.RawMessage `json:"musicPlatformLinks,omitempty"` // { spotify, appleMusic, youtubeMusic }
	SourceLanguage          string          `json:"sourceLanguage"`
	PodProvider             string          `json:"podProvider"`
	PayoutCurrency          string          `json:"payoutCurrency"`
	PayoutBankInfoEncrypted *string         `json:"-"`
	Status                  string          `json:"status"`
	CreatedAt               time.Time       `json:"createdAt"`
	UpdatedAt               time.Time       `json:"updatedAt"`
}

const (
	ArtistStatusActive     = "active"
	ArtistStatusSuspended  = "suspended"
	ArtistStatusTerminated = "terminated"
)

const (
	PodProviderPrintful = "printful"
	PodProviderPrintify = "printify"
)

const (
	FulfillmentTypePod             = "pod"
	FulfillmentTypeSmallBatch      = "small_batch"
	FulfillmentTypeArtistInventory = "artist_inventory"
)

// MusicPlatformLinks holds URLs to music streaming platforms
type MusicPlatformLinks struct {
	Spotify       *string `json:"spotify,omitempty"`
	AppleMusic    *string `json:"appleMusic,omitempty"`
	YouTubeMusic  *string `json:"youtubeMusic,omitempty"`
	Bandcamp      *string `json:"bandcamp,omitempty"`
	SoundCloud    *string `json:"soundcloud,omitempty"`
}

type ArtistRepository interface {
	Create(ctx context.Context, artist *Artist) error
	GetByID(ctx context.Context, id uuid.UUID) (*Artist, error)
	GetByEmail(ctx context.Context, email string) (*Artist, error)
	GetBySlug(ctx context.Context, slug string) (*Artist, error)
	Update(ctx context.Context, artist *Artist) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]*Artist, int, error)
}
