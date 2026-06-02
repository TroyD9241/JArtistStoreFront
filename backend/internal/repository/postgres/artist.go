package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	artist "github.com/jartiststore/backend/internal/domain/artist"
)

// ArtistRepository implements artist.ArtistRepository using PostgreSQL
type ArtistRepository struct {
	db *sql.DB
}

// NewArtistRepository creates a new artist repository
func NewArtistRepository(db *sql.DB) *ArtistRepository {
	return &ArtistRepository{db: db}
}

// Create inserts a new artist
func (r *ArtistRepository) Create(ctx context.Context, a *artist.Artist) error {
	query := `
		INSERT INTO artists (
			id, slug, email, password_hash, name, bio, banner_url,
			social_links, featured_track_url, featured_track_platform,
			music_platform_links, source_language, pod_provider,
			payout_currency, payout_bank_info_encrypted, status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`
	_, err := r.db.ExecContext(ctx, query,
		a.ID, a.Slug, a.Email, a.PasswordHash, a.Name, a.Bio, a.BannerURL,
		a.SocialLinks, a.FeaturedTrackURL, a.FeaturedTrackPlatform,
		a.MusicPlatformLinks, a.SourceLanguage, a.PodProvider,
		a.PayoutCurrency, a.PayoutBankInfoEncrypted, a.Status,
	)
	if err != nil {
		return fmt.Errorf("create artist: %w", err)
	}
	return nil
}

// GetByID retrieves an artist by ID
func (r *ArtistRepository) GetByID(ctx context.Context, id uuid.UUID) (*artist.Artist, error) {
	query := `
		SELECT id, slug, email, password_hash, name, bio, banner_url,
			social_links, featured_track_url, featured_track_platform,
			music_platform_links, source_language, pod_provider,
			payout_currency, payout_bank_info_encrypted, status,
			created_at, updated_at
		FROM artists WHERE id = $1
	`
	a := &artist.Artist{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&a.ID, &a.Slug, &a.Email, &a.PasswordHash, &a.Name, &a.Bio, &a.BannerURL,
		&a.SocialLinks, &a.FeaturedTrackURL, &a.FeaturedTrackPlatform,
		&a.MusicPlatformLinks, &a.SourceLanguage, &a.PodProvider,
		&a.PayoutCurrency, &a.PayoutBankInfoEncrypted, &a.Status,
		&a.CreatedAt, &a.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get artist by id: %w", err)
	}
	return a, nil
}

// GetByEmail retrieves an artist by email
func (r *ArtistRepository) GetByEmail(ctx context.Context, email string) (*artist.Artist, error) {
	query := `
		SELECT id, slug, email, password_hash, name, bio, banner_url,
			social_links, featured_track_url, featured_track_platform,
			music_platform_links, source_language, pod_provider,
			payout_currency, payout_bank_info_encrypted, status,
			created_at, updated_at
		FROM artists WHERE email = $1
	`
	a := &artist.Artist{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&a.ID, &a.Slug, &a.Email, &a.PasswordHash, &a.Name, &a.Bio, &a.BannerURL,
		&a.SocialLinks, &a.FeaturedTrackURL, &a.FeaturedTrackPlatform,
		&a.MusicPlatformLinks, &a.SourceLanguage, &a.PodProvider,
		&a.PayoutCurrency, &a.PayoutBankInfoEncrypted, &a.Status,
		&a.CreatedAt, &a.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get artist by email: %w", err)
	}
	return a, nil
}

// GetBySlug retrieves an artist by slug
func (r *ArtistRepository) GetBySlug(ctx context.Context, slug string) (*artist.Artist, error) {
	query := `
		SELECT id, slug, email, password_hash, name, bio, banner_url,
			social_links, featured_track_url, featured_track_platform,
			music_platform_links, source_language, pod_provider,
			payout_currency, payout_bank_info_encrypted, status,
			created_at, updated_at
		FROM artists WHERE slug = $1 AND status = 'active'
	`
	a := &artist.Artist{}
	err := r.db.QueryRowContext(ctx, query, slug).Scan(
		&a.ID, &a.Slug, &a.Email, &a.PasswordHash, &a.Name, &a.Bio, &a.BannerURL,
		&a.SocialLinks, &a.FeaturedTrackURL, &a.FeaturedTrackPlatform,
		&a.MusicPlatformLinks, &a.SourceLanguage, &a.PodProvider,
		&a.PayoutCurrency, &a.PayoutBankInfoEncrypted, &a.Status,
		&a.CreatedAt, &a.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get artist by slug: %w", err)
	}
	return a, nil
}

// Update updates an artist
func (r *ArtistRepository) Update(ctx context.Context, a *artist.Artist) error {
	query := `
		UPDATE artists SET
			slug = $2, email = $3, name = $4, bio = $5, banner_url = $6,
			social_links = $7, featured_track_url = $8, featured_track_platform = $9,
			music_platform_links = $10, source_language = $11, pod_provider = $12,
			payout_currency = $13, payout_bank_info_encrypted = $14, status = $15,
			updated_at = NOW()
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query,
		a.ID, a.Slug, a.Email, a.Name, a.Bio, a.BannerURL,
		a.SocialLinks, a.FeaturedTrackURL, a.FeaturedTrackPlatform,
		a.MusicPlatformLinks, a.SourceLanguage, a.PodProvider,
		a.PayoutCurrency, a.PayoutBankInfoEncrypted, a.Status,
	)
	if err != nil {
		return fmt.Errorf("update artist: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("artist not found")
	}
	return nil
}

// Delete removes an artist (soft delete by setting status)
func (r *ArtistRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE artists SET status = 'terminated', updated_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete artist: %w", err)
	}
	return nil
}

// List retrieves artists with pagination
func (r *ArtistRepository) List(ctx context.Context, limit, offset int) ([]*artist.Artist, int, error) {
	countQuery := `SELECT COUNT(*) FROM artists WHERE status = 'active'`
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count artists: %w", err)
	}

	query := `
		SELECT id, slug, email, password_hash, name, bio, banner_url,
			social_links, featured_track_url, featured_track_platform,
			music_platform_links, source_language, pod_provider,
			payout_currency, payout_bank_info_encrypted, status,
			created_at, updated_at
		FROM artists WHERE status = 'active'
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list artists: %w", err)
	}
	defer rows.Close()

	var artists []*artist.Artist
	for rows.Next() {
		a := &artist.Artist{}
		if err := rows.Scan(
			&a.ID, &a.Slug, &a.Email, &a.PasswordHash, &a.Name, &a.Bio, &a.BannerURL,
			&a.SocialLinks, &a.FeaturedTrackURL, &a.FeaturedTrackPlatform,
			&a.MusicPlatformLinks, &a.SourceLanguage, &a.PodProvider,
			&a.PayoutCurrency, &a.PayoutBankInfoEncrypted, &a.Status,
			&a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan artist: %w", err)
		}
		artists = append(artists, a)
	}

	return artists, total, nil
}

// SlugExists checks if a slug is already taken
func (r *ArtistRepository) SlugExists(ctx context.Context, slug string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM artists WHERE slug = $1`
	if err := r.db.QueryRowContext(ctx, query, slug).Scan(&count); err != nil {
		return false, fmt.Errorf("check slug: %w", err)
	}
	return count > 0, nil
}

// GenerateSlug creates a URL-friendly slug from artist name
func GenerateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "'", "")
	slug = strings.ReplaceAll(slug, "\"", "")
	var result strings.Builder
	for _, c := range slug {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' {
			result.WriteRune(c)
		}
	}
	return strings.Trim(result.String(), "-")
}