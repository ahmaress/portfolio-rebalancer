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

type RebalanceRepository struct {
	client *Client
}

func NewRebalanceRepository(client *Client) *RebalanceRepository {
	return &RebalanceRepository{client: client}
}

func (r *RebalanceRepository) Create(ctx context.Context, rb *model.Rebalance) error {
	return r.index(ctx, rb, "create")
}

func (r *RebalanceRepository) Update(ctx context.Context, rb *model.Rebalance) error {
	return r.index(ctx, rb, "index")
}

func (r *RebalanceRepository) index(ctx context.Context, rb *model.Rebalance, opType string) error {
	body, err := json.Marshal(rb)
	if err != nil {
		return fmt.Errorf("marshaling rebalance: %w", err)
	}
	es := r.client.ES
	res, err := es.Index(
		r.client.Indices.Rebalances,
		bytes.NewReader(body),
		es.Index.WithDocumentID(rb.ID),
		es.Index.WithOpType(opType),
		es.Index.WithContext(ctx),
		es.Index.WithRefresh(refreshPolicy),
	)
	if err != nil {
		return fmt.Errorf("indexing rebalance: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusConflict {
		return repository.ErrAlreadyExists
	}
	if res.IsError() {
		return esError("indexing rebalance", res, res.Body)
	}
	return nil
}

func (r *RebalanceRepository) Get(ctx context.Context, id string) (*model.Rebalance, error) {
	es := r.client.ES
	res, err := es.Get(r.client.Indices.Rebalances, id, es.Get.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("getting rebalance: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return nil, repository.ErrNotFound
	}
	if res.IsError() {
		return nil, esError("getting rebalance", res, res.Body)
	}
	var result struct {
		Source model.Rebalance `json:"_source"`
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding rebalance: %w", err)
	}
	return &result.Source, nil
}

func (r *RebalanceRepository) Delete(ctx context.Context, id string) error {
	es := r.client.ES
	res, err := es.Delete(
		r.client.Indices.Rebalances,
		id,
		es.Delete.WithContext(ctx),
		es.Delete.WithRefresh(refreshPolicy),
	)
	if err != nil {
		return fmt.Errorf("deleting rebalance: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return repository.ErrNotFound
	}
	if res.IsError() {
		return esError("deleting rebalance", res, res.Body)
	}
	return nil
}
