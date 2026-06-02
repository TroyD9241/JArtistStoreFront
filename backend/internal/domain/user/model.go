package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Type         string    `json:"type"` // "artist" or "customer"
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

const (
	UserTypeArtist   = "artist"
	UserTypeCustomer = "customer"
)

const (
	UserStatusActive    = "active"
	UserStatusSuspended = "suspended"
)

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type FanSignup struct {
	ID        uuid.UUID `json:"id"`
	ArtistID  uuid.UUID `json:"artistId"`
	Email     string    `json:"email"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

const (
	FanSignupStatusActive       = "active"
	FanSignupStatusUnsubscribed = "unsubscribed"
)

type FanSignupRepository interface {
	Create(ctx context.Context, signup *FanSignup) error
	GetByArtistID(ctx context.Context, artistID uuid.UUID) ([]*FanSignup, error)
	Unsubscribe(ctx context.Context, email string) error
}
