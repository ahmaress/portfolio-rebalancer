package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"portfolio-rebalancer/internal/domain/model"
)

type TransactionRepository struct {
	client *Client
}

func NewTransactionRepository(client *Client) *TransactionRepository {
	return &TransactionRepository{client: client}
}

func (r *TransactionRepository) BulkSave(ctx context.Context, txns []*model.RebalanceTransaction) error {
	if len(txns) == 0 {
		return nil
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf) // Encode appends the newline NDJSON needs
	for _, txn := range txns {
		meta := map[string]any{
			"index": map[string]any{"_index": r.client.Indices.Transactions, "_id": txn.ID},
		}
		if err := enc.Encode(meta); err != nil {
			return fmt.Errorf("marshaling transaction metadata: %w", err)
		}
		if err := enc.Encode(txn); err != nil {
			return fmt.Errorf("marshaling transaction: %w", err)
		}
	}

	es := r.client.ES
	res, err := es.Bulk(
		&buf,
		es.Bulk.WithContext(ctx),
		es.Bulk.WithRefresh(refreshPolicy),
	)
	if err != nil {
		return fmt.Errorf("bulk indexing transactions: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return esError("bulk indexing transactions", res, res.Body)
	}

	var bulkResult struct {
		Errors bool `json:"errors"`
		Items  []map[string]struct {
			ID     string          `json:"_id"`
			Status int             `json:"status"`
			Error  json.RawMessage `json:"error"`
		} `json:"items"`
	}
	if err := json.NewDecoder(res.Body).Decode(&bulkResult); err != nil {
		return fmt.Errorf("decoding bulk response: %w", err)
	}
	if !bulkResult.Errors {
		return nil
	}

	// Report every failed item, not just the first one.
	var failures []string
	for _, item := range bulkResult.Items {
		for _, op := range item {
			if len(op.Error) > 0 {
				failures = append(failures, fmt.Sprintf("%s (status %d): %s", op.ID, op.Status, op.Error))
			}
		}
	}
	return fmt.Errorf("bulk save: %d of %d transactions failed: %s",
		len(failures), len(txns), strings.Join(failures, "; "))
}
