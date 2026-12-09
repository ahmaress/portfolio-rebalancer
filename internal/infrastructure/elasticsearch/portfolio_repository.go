package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"portfolio-rebalancer/internal/domain/model"
	"portfolio-rebalancer/internal/domain/repository"
)

type PortfolioRepository struct {
	client *Client
}

func NewPortfolioRepository(client *Client) *PortfolioRepository {
	return &PortfolioRepository{client: client}
}

func (r *PortfolioRepository) Create(ctx context.Context, portfolio *model.Portfolio) error {
	return r.index(ctx, portfolio, "create")
}

// Update overwrites an existing portfolio. The ES Update API is deliberately
// not used: its partial-doc merge would keep assets removed from the allocation.
func (r *PortfolioRepository) Update(ctx context.Context, portfolio *model.Portfolio) error {
	if _, err := r.GetByUserID(ctx, portfolio.UserID); err != nil {
		return err
	}
	return r.index(ctx, portfolio, "index")
}

func (r *PortfolioRepository) index(ctx context.Context, portfolio *model.Portfolio, opType string) error {
	body, err := json.Marshal(portfolio)
	if err != nil {
		return fmt.Errorf("marshaling portfolio: %w", err)
	}

	es := r.client.ES
	res, err := es.Index(
		r.client.Indices.Portfolios,
		bytes.NewReader(body),
		es.Index.WithDocumentID(portfolio.UserID),
		es.Index.WithOpType(opType),
		es.Index.WithContext(ctx),
		es.Index.WithRefresh(refreshPolicy),
	)
	if err != nil {
		return fmt.Errorf("indexing portfolio: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusConflict {
		return repository.ErrAlreadyExists
	}
	if res.IsError() {
		return esError("indexing portfolio", res, res.Body)
	}
	return nil
}

func (r *PortfolioRepository) GetByUserID(ctx context.Context, userID string) (*model.Portfolio, error) {
	es := r.client.ES
	res, err := es.Get(r.client.Indices.Portfolios, userID, es.Get.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("getting portfolio: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return nil, repository.ErrNotFound
	}
	if res.IsError() {
		return nil, esError("getting portfolio", res, res.Body)
	}

	var result struct {
		Source model.Portfolio `json:"_source"`
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding portfolio response: %w", err)
	}
	return &result.Source, nil
}

func (r *PortfolioRepository) Delete(ctx context.Context, userID string) error {
	es := r.client.ES
	res, err := es.Delete(
		r.client.Indices.Portfolios,
		userID,
		es.Delete.WithContext(ctx),
		es.Delete.WithRefresh(refreshPolicy),
	)
	if err != nil {
		return fmt.Errorf("deleting portfolio: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return repository.ErrNotFound
	}
	if res.IsError() {
		return esError("deleting portfolio", res, res.Body)
	}
	return nil
}
