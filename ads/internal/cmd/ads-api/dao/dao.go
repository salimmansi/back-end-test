package dao

import (
	"context"
	"time"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// Store reads and writes ads. It is implemented both by the DAO, where every call is its own transaction, and by a Tx opened from it.
type Store interface {
	// CreateAd inserts an ad and returns its generated identifier.
	CreateAd(ctx context.Context, req CreateAdRequest) (domain.AdID, error)
	// GetAdByID returns a single ad, or ErrNotFound.
	GetAdByID(ctx context.Context, id domain.AdID) (domain.Ad, error)
	// DeleteAd permanently deletes an ad owned by the given user. It returns ErrNotFound when no ad matches both the identifier and the owner.
	DeleteAd(ctx context.Context, id domain.AdID, ownerID domain.UserID) error
	// SearchAds returns the ads matching the filters, newest first.
	SearchAds(ctx context.Context, req SearchAdsRequest) ([]domain.Ad, error)
}

// DAO stores and retrieves ads.
type DAO interface {
	Store
	// Begin opens a transaction. Every call made on the returned Tx is part of it, and the caller must end it with Commit or Rollback.
	Begin(ctx context.Context) (Tx, error)
}

// Tx is a Store scoped to an opened transaction.
type Tx interface {
	Store
	// StartImport records an import, to be completed with FinishImport in the same transaction. If the key was already used, it returns the previous import instead of nil. A concurrent import with the same key waits for this transaction to end.
	StartImport(ctx context.Context, key ImportKey, requestHash string) (*Import, error)
	// FinishImport saves the ads created by an import recorded with StartImport.
	FinishImport(ctx context.Context, key ImportKey, adIDs []domain.AdID) error
	// LockPublications makes the other transactions locking the same user wait for the end of this one.
	LockPublications(ctx context.Context, ownerID domain.UserID) error
	// ListPublications returns, for each publication of the user within the window, the time left before it leaves the window, shortest first.
	ListPublications(ctx context.Context, ownerID domain.UserID, window time.Duration) ([]time.Duration, error)
	// RecordPublication adds a publication for the user, and forgets the ones older than the window.
	RecordPublication(ctx context.Context, ownerID domain.UserID, window time.Duration) error
	// Commit applies every change made through the transaction.
	Commit() error
	// Rollback discards every change made through the transaction. Calling it on an already committed transaction does nothing, so `defer func() { _ = tx.Rollback() }()` is a safe guard.
	Rollback() error
}

// SearchAdsRequest describes an ad search. Zero values mean "no filter on this field".
type SearchAdsRequest struct {
	OwnerID       domain.UserID
	MinPriceCents int64
	MaxPriceCents int64
	Title         string
	// After excludes the ads up to this position in the list.
	After *domain.AdCursor
	// Limit is the maximum number of ads to return. It is mandatory.
	Limit int
}

// CreateAdRequest carries the data needed to create an ad.
type CreateAdRequest struct {
	Title      string
	PriceCents int64
	PhotoURL   string
	OwnerID    domain.UserID
}

// ImportKey identifies an import. Each user has their own idempotency keys.
type ImportKey struct {
	OwnerID        domain.UserID
	IdempotencyKey string
}

// Import is an import already completed.
type Import struct {
	// RequestHash is a digest of the imported ads, used to detect a key reused for other ads.
	RequestHash string
	AdIDs       []domain.AdID
}

const (
	// ErrNotFound is returned when no ad matches the requested identifier.
	ErrNotFound sentinelError = "ad not found"
	// ErrUnknownOwner is returned when an ad references a user that does not exist.
	ErrUnknownOwner sentinelError = "unknown owner"
)

type sentinelError string

// Error implements the error interface.
func (e sentinelError) Error() string { return string(e) }
