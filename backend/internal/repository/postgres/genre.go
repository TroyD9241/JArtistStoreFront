package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	domainpkg "github.com/jartiststore/backend/internal/domain/product"
)

// GenreRepository implements domainpkg.GenreRepository using PostgreSQL
type GenreRepository struct {
	db *sql.DB
}

// NewGenreRepository creates a new genre repository
func NewGenreRepository(db *sql.DB) *GenreRepository {
	return &GenreRepository{db: db}
}

// Create inserts a new genre
func (r *GenreRepository) Create(ctx context.Context, g *domainpkg.Genre) error {
	query := `
		INSERT INTO genres (id, parent_id, name, slug, description, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, query, g.ID, g.ParentID, g.Name, g.Slug, g.Description, g.SortOrder)
	if err != nil {
		return fmt.Errorf("create genre: %w", err)
	}
	return nil
}

// GetByID retrieves a genre by ID
func (r *GenreRepository) GetByID(ctx context.Context, id uuid.UUID) (*domainpkg.Genre, error) {
	query := `
		SELECT id, parent_id, name, slug, description, sort_order, created_at
		FROM genres WHERE id = $1
	`
	g := &domainpkg.Genre{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&g.ID, &g.ParentID, &g.Name, &g.Slug, &g.Description, &g.SortOrder, &g.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get genre by id: %w", err)
	}
	return g, nil
}

// GetBySlug retrieves a genre by slug
func (r *GenreRepository) GetBySlug(ctx context.Context, slug string) (*domainpkg.Genre, error) {
	query := `
		SELECT id, parent_id, name, slug, description, sort_order, created_at
		FROM genres WHERE slug = $1
	`
	g := &domainpkg.Genre{}
	err := r.db.QueryRowContext(ctx, query, slug).Scan(
		&g.ID, &g.ParentID, &g.Name, &g.Slug, &g.Description, &g.SortOrder, &g.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get genre by slug: %w", err)
	}
	return g, nil
}

// Update updates a genre
func (r *GenreRepository) Update(ctx context.Context, g *domainpkg.Genre) error {
	query := `
		UPDATE genres SET
			parent_id = $2, name = $3, slug = $4, description = $5, sort_order = $6
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query, g.ID, g.ParentID, g.Name, g.Slug, g.Description, g.SortOrder)
	if err != nil {
		return fmt.Errorf("update genre: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("genre not found")
	}
	return nil
}

// GetChildren retrieves child genres for a parent
func (r *GenreRepository) GetChildren(ctx context.Context, parentID uuid.UUID) ([]*domainpkg.Genre, error) {
	query := `
		SELECT id, parent_id, name, slug, description, sort_order, created_at
		FROM genres WHERE parent_id = $1
		ORDER BY sort_order ASC, name ASC
	`
	rows, err := r.db.QueryContext(ctx, query, parentID)
	if err != nil {
		return nil, fmt.Errorf("get genre children: %w", err)
	}
	defer rows.Close()

	var genres []*domainpkg.Genre
	for rows.Next() {
		g := &domainpkg.Genre{}
		if err := rows.Scan(
			&g.ID, &g.ParentID, &g.Name, &g.Slug, &g.Description, &g.SortOrder, &g.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan genre: %w", err)
		}
		genres = append(genres, g)
	}

	return genres, nil
}

// GetTree retrieves the full genre tree (root genres with nested children)
func (r *GenreRepository) GetTree(ctx context.Context) ([]*domainpkg.Genre, error) {
	query := `
		SELECT id, parent_id, name, slug, description, sort_order, created_at
		FROM genres
		ORDER BY sort_order ASC, name ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get genre tree: %w", err)
	}
	defer rows.Close()

	var allGenres []*domainpkg.Genre
	for rows.Next() {
		g := &domainpkg.Genre{}
		if err := rows.Scan(
			&g.ID, &g.ParentID, &g.Name, &g.Slug, &g.Description, &g.SortOrder, &g.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan genre: %w", err)
		}
		allGenres = append(allGenres, g)
	}

	// Build tree structure
	var rootGenres []*domainpkg.Genre
	for _, g := range allGenres {
		if g.ParentID == nil {
			rootGenres = append(rootGenres, g)
		}
	}

	return rootGenres, nil
}