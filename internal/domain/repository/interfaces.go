package repository

import (
	"context"

	"portfolio-rebalancer/internal/domain/model"
)

type PortfolioRepository interface {
	Create(ctx context.Context, portfolio *model.Portfolio) error
	GetByUserID(ctx context.Context, userID string) (*model.Portfolio, error)
	// Update replaces an existing portfolio; returns ErrNotFound if absent.
	Update(ctx context.Context, portfolio *model.Portfolio) error
	Delete(ctx context.Context, userID string) error
}

// TransactionQuery filters and paginates transaction listings.
type TransactionQuery struct {
	UserID      string
	RebalanceID string // optional
	Limit       int
	Offset      int
}

type TransactionRepository interface {
	// BulkSave upserts transactions by ID, so re-saving the same batch is a no-op.
	BulkSave(ctx context.Context, txns []*model.RebalanceTransaction) error
	// List returns matching transactions (newest first) and the total match count.
	List(ctx context.Context, q TransactionQuery) ([]*model.RebalanceTransaction, int, error)
}

type RebalanceRepository interface {
	// Create stores a new rebalance; returns ErrAlreadyExists if the ID is taken.
	Create(ctx context.Context, r *model.Rebalance) error
	Get(ctx context.Context, id string) (*model.Rebalance, error)
	Update(ctx context.Context, r *model.Rebalance) error
	Delete(ctx context.Context, id string) error
	// ListByUser returns the user's rebalances (newest first) and the total count.
	ListByUser(ctx context.Context, userID string, limit, offset int) ([]*model.Rebalance, int, error)
}
