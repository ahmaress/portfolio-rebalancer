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
