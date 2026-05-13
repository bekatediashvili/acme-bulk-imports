package strategies

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/domain/entrycontent"
)

type CustomersClient interface {
	UpsertCustomer(ctx context.Context, in entrycontent.CustomerRow) (id string, err error)
}

type CustomerImport struct {
	customers CustomersClient
}

func NewCustomerImport(c CustomersClient) *CustomerImport {
	return &CustomerImport{customers: c}
}

func (s *CustomerImport) ShouldIgnoreRetries() bool { return true }

func (s *CustomerImport) Process(ctx context.Context, entry *domain.Entry) (string, error) {
	row := entrycontent.CustomerRow{}
	if err := entry.Content.Unmarshal(&row); err != nil {
		return "", fmt.Errorf("decode customer row: %w", err)
	}

	if row.ExternalID == "" {
		return "", errors.New("external_id is required")
	}
	if !strings.Contains(row.Email, "@") {
		return "", fmt.Errorf("invalid email %q", row.Email)
	}

	id, err := s.customers.UpsertCustomer(ctx, row)
	if err != nil {
		return "", fmt.Errorf("customers upsert ext=%s: %w", row.ExternalID, err)
	}
	return id, nil
}
