package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	domainpkg "github.com/jartiststore/backend/internal/domain/product"
)

// CategoryRepository implements domainpkg.CategoryRepository using PostgreSQL
type CategoryRepository struct {
	db *sql.DB
}

// NewCategoryRepository creates a new category repository
func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// Create inserts a new category
func (r *CategoryRepository) Create(ctx context.Context, c *domainpkg.Category) error {
	query := `
		INSERT INTO categories (id, name, slug, description, sort_order)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.ExecContext(ctx, query, c.ID, c.Name, c.Slug, c.Description, c.SortOrder)
	if err != nil {
		return fmt.Errorf("create category: %w", err)
	}
	return nil
}

// GetByID retrieves a category by ID
func (r *CategoryRepository) GetByID(ctx context.Context, id uuid.UUID) (*domainpkg.Category, error) {
	query := `
		SELECT id, name, slug, description, sort_order, created_at
		FROM categories WHERE id = $1
	`
	c := &domainpkg.Category{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&c.ID, &c.Name, &c.Slug, &c.Description, &c.SortOrder, &c.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get category by id: %w", err)
	}
	return c, nil
}

// GetBySlug retrieves a category by slug
func (r *CategoryRepository) GetBySlug(ctx context.Context, slug string) (*domainpkg.Category, error) {
	query := `
		SELECT id, name, slug, description, sort_order, created_at
		FROM categories WHERE slug = $1
	`
	c := &domainpkg.Category{}
	err := r.db.QueryRowContext(ctx, query, slug).Scan(
		&c.ID, &c.Name, &c.Slug, &c.Description, &c.SortOrder, &c.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get category by slug: %w", err)
	}
	return c, nil
}

// Update updates a category
func (r *CategoryRepository) Update(ctx context.Context, c *domainpkg.Category) error {
	query := `
		UPDATE categories SET
			name = $2, slug = $3, description = $4, sort_order = $5
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query, c.ID, c.Name, c.Slug, c.Description, c.SortOrder)
	if err != nil {
		return fmt.Errorf("update category: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("category not found")
	}
	return nil
}

// List retrieves all categories
func (r *CategoryRepository) List(ctx context.Context) ([]*domainpkg.Category, error) {
	query := `
		SELECT id, name, slug, description, sort_order, created_at
		FROM categories
		ORDER BY sort_order ASC, name ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()

	var categories []*domainpkg.Category
	for rows.Next() {
		c := &domainpkg.Category{}
		if err := rows.Scan(
			&c.ID, &c.Name, &c.Slug, &c.Description, &c.SortOrder, &c.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		categories = append(categories, c)
	}

	return categories, nil
}