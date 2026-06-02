package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Order struct {
	ID                  uuid.UUID       `json:"id"`
	OrderNumber         string          `json:"orderNumber"`
	CustomerID          *uuid.UUID      `json:"customerId,omitempty"`
	CustomerEmail       string          `json:"customerEmail"`
	Status              string          `json:"status"`
	SubtotalCents       int             `json:"subtotalCents"`
	ShippingCents       int             `json:"shippingCents"`
	TaxCents            int             `json:"taxCents"`
	TotalCents          int             `json:"totalCents"`
	Currency            string          `json:"currency"`
	ShippingAddress     json.RawMessage `json:"shippingAddress,omitempty"`
	StripePaymentIntent *string         `json:"stripePaymentIntent,omitempty"`
	StripeSessionID     *string         `json:"stripeSessionId,omitempty"`
	PodOrderID          *string         `json:"podOrderId,omitempty"`
	PodTrackingNumber   *string         `json:"podTrackingNumber,omitempty"`
	PodTrackingURL      *string         `json:"podTrackingUrl,omitempty"`
	RefundAmountCents   int             `json:"refundAmountCents"`
	RefundedAt          *time.Time      `json:"refundedAt,omitempty"`
	CreatedAt           time.Time       `json:"createdAt"`
	UpdatedAt           time.Time       `json:"updatedAt"`
}

// OrderItem represents a line item in an order
type OrderItem struct {
	ID             uuid.UUID `json:"id"`
	OrderID        uuid.UUID `json:"orderId"`
	ProductID      uuid.UUID `json:"productId"`
	ArtistID       uuid.UUID `json:"artistId"`
	Quantity       int       `json:"quantity"`
	UnitPriceCents int       `json:"unitPriceCents"`
	PodItemID      *string   `json:"podItemId,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
}

const (
	OrderStatusPending    = "pending"
	OrderStatusPaid       = "paid"
	OrderStatusProcessing = "processing"
	OrderStatusShipped    = "shipped"
	OrderStatusDelivered  = "delivered"
	OrderStatusCancelled  = "cancelled"
	OrderStatusFailed     = "failed"
)

type OrderRepository interface {
	Create(ctx context.Context, order *Order) error
	GetByID(ctx context.Context, id uuid.UUID) (*Order, error)
	GetByOrderNumber(ctx context.Context, orderNumber string) (*Order, error)
	Update(ctx context.Context, order *Order) error
	AddItem(ctx context.Context, item *OrderItem) error
	GetItems(ctx context.Context, orderID uuid.UUID) ([]*OrderItem, error)
	ListByCustomer(ctx context.Context, customerID uuid.UUID, limit, offset int) ([]*Order, int, error)
	ListByArtist(ctx context.Context, artistID uuid.UUID, limit, offset int) ([]*Order, int, error)
}

type Customer struct {
	ID             uuid.UUID       `json:"id"`
	Email          string          `json:"email"`
	PasswordHash   *string         `json:"-"`
	FirstName      *string         `json:"firstName,omitempty"`
	LastName       *string         `json:"lastName,omitempty"`
	DefaultAddress json.RawMessage `json:"defaultAddress,omitempty"`
	Status         string          `json:"status"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

const (
	CustomerStatusActive    = "active"
	CustomerStatusSuspended = "suspended"
)

type CustomerRepository interface {
	Create(ctx context.Context, customer *Customer) error
	GetByID(ctx context.Context, id uuid.UUID) (*Customer, error)
	GetByEmail(ctx context.Context, email string) (*Customer, error)
	Update(ctx context.Context, customer *Customer) error
}

type Royalty struct {
	ID               uuid.UUID  `json:"id"`
	ArtistID         uuid.UUID  `json:"artistId"`
	OrderID          uuid.UUID  `json:"orderId"`
	OrderItemID      uuid.UUID  `json:"orderItemId"`
	GrossSalesCents  int        `json:"grossSalesCents"`
	PlatformFeeCents int        `json:"platformFeeCents"`
	NetRoyaltyCents  int        `json:"netRoyaltyCents"`
	Currency         string     `json:"currency"`
	ExchangeRate     *float64   `json:"exchangeRate,omitempty"`
	PayoutAmountJPY  *int       `json:"payoutAmountJpy,omitempty"`
	Status           string     `json:"status"`
	CreatedAt        time.Time  `json:"createdAt"`
	PaidAt           *time.Time `json:"paidAt,omitempty"`
}

const (
	RoyaltyStatusPending  = "pending"
	RoyaltyStatusApproved = "approved"
	RoyaltyStatusPaid     = "paid"
)

type RoyaltyRepository interface {
	Create(ctx context.Context, royalty *Royalty) error
	GetByID(ctx context.Context, id uuid.UUID) (*Royalty, error)
	GetByArtist(ctx context.Context, artistID uuid.UUID, limit, offset int) ([]*Royalty, int, error)
	GetPendingByArtist(ctx context.Context, artistID uuid.UUID) ([]*Royalty, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
}

type Payout struct {
	ID               uuid.UUID  `json:"id"`
	ArtistID         uuid.UUID  `json:"artistId"`
	TotalCents       int        `json:"totalCents"`
	TotalJPY         int        `json:"totalJpy"`
	ExchangeRate     float64    `json:"exchangeRate"`
	StripeTransferID *string    `json:"stripeTransferId,omitempty"`
	Status           string     `json:"status"`
	InitiatedAt      time.Time  `json:"initiatedAt"`
	CompletedAt      *time.Time `json:"completedAt,omitempty"`
}

const (
	PayoutStatusPending    = "pending"
	PayoutStatusProcessing = "processing"
	PayoutStatusCompleted  = "completed"
	PayoutStatusFailed     = "failed"
)

type PayoutRepository interface {
	Create(ctx context.Context, payout *Payout) error
	GetByID(ctx context.Context, id uuid.UUID) (*Payout, error)
	GetByArtist(ctx context.Context, artistID uuid.UUID, limit, offset int) ([]*Payout, int, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
}
