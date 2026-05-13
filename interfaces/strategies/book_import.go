// Package strategies contains one FileProcessor implementation per FileType.
// Each strategy translates a generic Entry payload into the domain-specific
// HTTP/RPC call against the owning service (catalog, customers, orders, …).
package strategies

import (
	"context"
	"errors"
	"fmt"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/domain/entrycontent"
)

// CatalogClient is the upstream service contract. Production wires this to an
// HTTP client; tests pass a fake.
type CatalogClient interface {
	UpsertBook(ctx context.Context, in entrycontent.BookRow) (id string, err error)
}

type BookImport struct {
	catalog CatalogClient
}

func NewBookImport(catalog CatalogClient) *BookImport {
	return &BookImport{catalog: catalog}
}

func (s *BookImport) ShouldIgnoreRetries() bool { return true }

func (s *BookImport) Process(ctx context.Context, entry *domain.Entry) (string, error) {
	row := entrycontent.BookRow{}
	if err := entry.Content.Unmarshal(&row); err != nil {
		return "", fmt.Errorf("decode book row: %w", err)
	}

	if row.ISBN == "" {
		return "", errors.New("isbn is required")
	}
	if row.PriceCents < 0 {
		return "", fmt.Errorf("price must be >= 0, got %d", row.PriceCents)
	}

	id, err := s.catalog.UpsertBook(ctx, row)
	if err != nil {
		return "", fmt.Errorf("catalog upsert isbn=%s: %w", row.ISBN, err)
	}
	return id, nil
}
