package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	domainpkg "github.com/jartiststore/backend/internal/domain/product"
)

// ProductRepository implements domainpkg.ProductRepository using PostgreSQL
type ProductRepository struct {
	db *sql.DB
}

// NewProductRepository creates a new product repository
func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// Create inserts a new product
func (r *ProductRepository) Create(ctx context.Context, p *domainpkg.Product) error {
	query := `
		INSERT INTO products (
			id, artist_id, category_id, name, description, price_cents,
			images, size_chart, fulfillment_type, pod_product_id,
			pod_variant_id, inventory_count, low_stock_threshold, status, publish_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`
	_, err := r.db.ExecContext(ctx, query,
		p.ID, p.ArtistID, p.CategoryID, p.Name, p.Description, p.PriceCents,
		p.Images, p.SizeChart, p.FulfillmentType, p.PodProductID,
		p.PodVariantID, p.InventoryCount, p.LowStockThreshold, p.Status, p.PublishAt,
	)
	if err != nil {
		return fmt.Errorf("create product: %w", err)
	}
	return nil
}

// GetByID retrieves a product by ID
func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (*domainpkg.Product, error) {
	query := `
		SELECT id, artist_id, category_id, name, description, price_cents,
			images, size_chart, fulfillment_type, pod_product_id,
			pod_variant_id, inventory_count, low_stock_threshold, status, publish_at,
			created_at, updated_at
		FROM products WHERE id = $1
	`
	p := &domainpkg.Product{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.ArtistID, &p.CategoryID, &p.Name, &p.Description, &p.PriceCents,
		&p.Images, &p.SizeChart, &p.FulfillmentType, &p.PodProductID,
		&p.PodVariantID, &p.InventoryCount, &p.LowStockThreshold, &p.Status, &p.PublishAt,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get product by id: %w", err)
	}
	return p, nil
}

// GetByArtistID retrieves products for an artist
func (r *ProductRepository) GetByArtistID(ctx context.Context, artistID uuid.UUID, limit, offset int) ([]*domainpkg.Product, int, error) {
	countQuery := `SELECT COUNT(*) FROM products WHERE artist_id = $1`
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, artistID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	query := `
		SELECT id, artist_id, category_id, name, description, price_cents,
			images, size_chart, fulfillment_type, pod_product_id,
			pod_variant_id, inventory_count, low_stock_threshold, status, publish_at,
			created_at, updated_at
		FROM products WHERE artist_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, query, artistID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list products by artist: %w", err)
	}
	defer rows.Close()

	var products []*domainpkg.Product
	for rows.Next() {
		p := &domainpkg.Product{}
		if err := rows.Scan(
			&p.ID, &p.ArtistID, &p.CategoryID, &p.Name, &p.Description, &p.PriceCents,
			&p.Images, &p.SizeChart, &p.FulfillmentType, &p.PodProductID,
			&p.PodVariantID, &p.InventoryCount, &p.LowStockThreshold, &p.Status, &p.PublishAt,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}

	return products, total, nil
}

// GetBySlug retrieves a product by artist slug and product slug
func (r *ProductRepository) GetBySlug(ctx context.Context, artistSlug, productSlug string) (*domainpkg.Product, error) {
	query := `
		SELECT p.id, p.artist_id, p.category_id, p.name, p.description, p.price_cents,
			p.images, p.size_chart, p.fulfillment_type, p.pod_product_id,
			p.pod_variant_id, p.inventory_count, p.low_stock_threshold, p.status, p.publish_at,
			p.created_at, p.updated_at
		FROM products p
		JOIN artists a ON p.artist_id = a.id
		WHERE a.slug = $1 AND p.slug = $2 AND p.status = 'active'
	`
	p := &domainpkg.Product{}
	err := r.db.QueryRowContext(ctx, query, artistSlug, productSlug).Scan(
		&p.ID, &p.ArtistID, &p.CategoryID, &p.Name, &p.Description, &p.PriceCents,
		&p.Images, &p.SizeChart, &p.FulfillmentType, &p.PodProductID,
		&p.PodVariantID, &p.InventoryCount, &p.LowStockThreshold, &p.Status, &p.PublishAt,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get product by slug: %w", err)
	}
	return p, nil
}

// Update updates a product
func (r *ProductRepository) Update(ctx context.Context, p *domainpkg.Product) error {
	query := `
		UPDATE products SET
			category_id = $2, name = $3, description = $4, price_cents = $5,
			images = $6, size_chart = $7, fulfillment_type = $8, pod_product_id = $9,
			pod_variant_id = $10, inventory_count = $11, low_stock_threshold = $12,
			status = $13, publish_at = $14, updated_at = NOW()
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query,
		p.ID, p.CategoryID, p.Name, p.Description, p.PriceCents,
		p.Images, p.SizeChart, p.FulfillmentType, p.PodProductID,
		p.PodVariantID, p.InventoryCount, p.LowStockThreshold, p.Status, p.PublishAt,
	)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("product not found")
	}
	return nil
}

// Delete removes a product (soft delete by setting status)
func (r *ProductRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE products SET status = 'archived', updated_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	return nil
}

// ListByCategory retrieves products by category
func (r *ProductRepository) ListByCategory(ctx context.Context, categoryID uuid.UUID, limit, offset int) ([]*domainpkg.Product, int, error) {
	countQuery := `SELECT COUNT(*) FROM products WHERE category_id = $1 AND status = 'active'`
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, categoryID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	query := `
		SELECT id, artist_id, category_id, name, description, price_cents,
			images, size_chart, fulfillment_type, pod_product_id,
			pod_variant_id, inventory_count, low_stock_threshold, status, publish_at,
			created_at, updated_at
		FROM products WHERE category_id = $1 AND status = 'active'
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, query, categoryID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list products by category: %w", err)
	}
	defer rows.Close()

	var products []*domainpkg.Product
	for rows.Next() {
		p := &domainpkg.Product{}
		if err := rows.Scan(
			&p.ID, &p.ArtistID, &p.CategoryID, &p.Name, &p.Description, &p.PriceCents,
			&p.Images, &p.SizeChart, &p.FulfillmentType, &p.PodProductID,
			&p.PodVariantID, &p.InventoryCount, &p.LowStockThreshold, &p.Status, &p.PublishAt,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}

	return products, total, nil
}

// GenerateSlug creates a URL-friendly slug from product name
func GenerateProductSlug(name string) string {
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