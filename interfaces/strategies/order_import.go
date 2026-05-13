package strategies

import (
	"context"
	"errors"
	"fmt"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/domain/entrycontent"
)

type OrdersClient interface {
	CreateOrder(ctx context.Context, in entrycontent.OrderRow) (id string, err error)
}

type OrderImport struct {
	orders OrdersClient
}

func NewOrderImport(o OrdersClient) *OrderImport {
	return &OrderImport{orders: o}
}

func (s *OrderImport) ShouldIgnoreRetries() bool { return true }

func (s *OrderImport) Process(ctx context.Context, entry *domain.Entry) (string, error) {
	row := entrycontent.OrderRow{}
	if err := entry.Content.Unmarshal(&row); err != nil {
		return "", fmt.Errorf("decode order row: %w", err)
	}

	if row.ExternalID == "" {
		return "", errors.New("external_id is required")
	}
	if len(row.Items) == 0 {
		return "", errors.New("order must contain at least one item")
	}

	id, err := s.orders.CreateOrder(ctx, row)
	if err != nil {
		return "", fmt.Errorf("orders create ext=%s: %w", row.ExternalID, err)
	}
	return id, nil
}
