package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID                uuid.UUID       `json:"id"`
	ArtistID          uuid.UUID       `json:"artistId"`
	CategoryID        uuid.UUID       `json:"categoryId"`
	Name              string          `json:"name"`
	Description       *string         `json:"description,omitempty"`
	PriceCents        int             `json:"priceCents"`
	Images            json.RawMessage `json:"images,omitempty"`
	SizeChart         json.RawMessage `json:"sizeChart,omitempty"`
	FulfillmentType   string          `json:"fulfillmentType"`
	PodProductID      *string         `json:"podProductId,omitempty"`
	PodVariantID      *string         `json:"podVariantId,omitempty"`
	InventoryCount    int             `json:"inventoryCount"`
	LowStockThreshold int             `json:"lowStockThreshold"`
	Status            string          `json:"status"`
	PublishAt         *time.Time      `json:"publishAt,omitempty"`
	CreatedAt         time.Time       `json:"createdAt"`
	UpdatedAt         time.Time       `json:"updatedAt"`
}

const (
	ProductStatusDraft    = "draft"
	ProductStatusActive   = "active"
	ProductStatusArchived = "archived"
)

type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id uuid.UUID) (*Product, error)
	GetByArtistID(ctx context.Context, artistID uuid.UUID, limit, offset int) ([]*Product, int, error)
	GetBySlug(ctx context.Context, artistSlug, productSlug string) (*Product, error)
	Update(ctx context.Context, product *Product) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListByCategory(ctx context.Context, categoryID uuid.UUID, limit, offset int) ([]*Product, int, error)
}

type Category struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description,omitempty"`
	SortOrder   int       `json:"sortOrder"`
	CreatedAt   time.Time `json:"createdAt"`
}

type CategoryRepository interface {
	Create(ctx context.Context, category *Category) error
	GetByID(ctx context.Context, id uuid.UUID) (*Category, error)
	GetBySlug(ctx context.Context, slug string) (*Category, error)
	Update(ctx context.Context, category *Category) error
	List(ctx context.Context) ([]*Category, error)
}

type Genre struct {
	ID          uuid.UUID  `json:"id"`
	ParentID    *uuid.UUID `json:"parentId,omitempty"`
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	Description *string    `json:"description,omitempty"`
	SortOrder   int        `json:"sortOrder"`
	CreatedAt   time.Time  `json:"createdAt"`
}

type GenreRepository interface {
	Create(ctx context.Context, genre *Genre) error
	GetByID(ctx context.Context, id uuid.UUID) (*Genre, error)
	GetBySlug(ctx context.Context, slug string) (*Genre, error)
	Update(ctx context.Context, genre *Genre) error
	GetChildren(ctx context.Context, parentID uuid.UUID) ([]*Genre, error)
	GetTree(ctx context.Context) ([]*Genre, error)
}

type Manufacturer struct {
	ID               uuid.UUID `json:"id"`
	Name             string    `json:"name"`
	Type             string    `json:"type"`
	Website          *string   `json:"website,omitempty"`
	MinOrderQuantity int       `json:"minOrderQuantity"`
	LeadTimeDays     *int      `json:"leadTimeDays,omitempty"`
	ContactEmail     *string   `json:"contactEmail,omitempty"`
	Notes            *string   `json:"notes,omitempty"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"createdAt"`
}

type ManufacturerRepository interface {
	Create(ctx context.Context, m *Manufacturer) error
	GetByID(ctx context.Context, id uuid.UUID) (*Manufacturer, error)
	GetByType(ctx context.Context, manufacturerType string) ([]*Manufacturer, error)
	List(ctx context.Context) ([]*Manufacturer, error)
}

type InventoryItem struct {
	ID             uuid.UUID  `json:"id"`
	ProductID      uuid.UUID  `json:"productId"`
	SKU            string     `json:"sku"`
	Quantity       int        `json:"quantity"`
	UnitCostCents  int        `json:"unitCostCents"`
	ReorderPoint   int        `json:"reorderPoint"`
	ManufacturerID *uuid.UUID `json:"manufacturerId,omitempty"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}
