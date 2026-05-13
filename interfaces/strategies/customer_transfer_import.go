package strategies

import (
	"context"
	"errors"
	"fmt"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/domain/entrycontent"
)

// CustomerTransferClient performs a *mutating* operation. Unlike most import
// types this is bulk-edit, not bulk-insert — see ShouldIgnoreRetries below.
type CustomerTransferClient interface {
	TransferCustomer(ctx context.Context, in entrycontent.CustomerTransferRow) (id string, err error)
}

type CustomerTransferImport struct {
	transfers CustomerTransferClient
}

func NewCustomerTransferImport(t CustomerTransferClient) *CustomerTransferImport {
	return &CustomerTransferImport{transfers: t}
}

// ShouldIgnoreRetries returns false because this strategy mutates state in
// upstream stores. The original "imports were inserts only" assumption no
// longer holds for bulk-edit flows; we let the consumer retry on failure
// rather than short-circuiting on a checksum match.
func (s *CustomerTransferImport) ShouldIgnoreRetries() bool { return false }

func (s *CustomerTransferImport) Process(ctx context.Context, entry *domain.Entry) (string, error) {
	row := entrycontent.CustomerTransferRow{}
	if err := entry.Content.Unmarshal(&row); err != nil {
		return "", fmt.Errorf("decode transfer row: %w", err)
	}

	switch {
	case row.CustomerExternalID == "":
		return "", errors.New("customer_external_id is required")
	case row.FromStoreID == "":
		return "", errors.New("from_store_id is required")
	case row.ToStoreID == "":
		return "", errors.New("to_store_id is required")
	case row.FromStoreID == row.ToStoreID:
		return "", errors.New("from_store_id and to_store_id must differ")
	}

	id, err := s.transfers.TransferCustomer(ctx, row)
	if err != nil {
		return "", fmt.Errorf("transfer customer=%s: %w", row.CustomerExternalID, err)
	}
	return id, nil
}
