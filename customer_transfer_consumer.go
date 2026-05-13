package main

import (
	"context"
	"fmt"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/domain/entrycontent"
	"github.com/bekatediashvili/acme-bulk-imports/interfaces/strategies"
	"github.com/bekatediashvili/acme-bulk-imports/usecases"
)

// customerTransferConsumerService is the canonical example of a *bulk-edit*
// import. Look at strategies.NewCustomerTransferImport: ShouldIgnoreRetries
// returns false so the consumer does not short-circuit on a checksum hit —
// the underlying call mutates state in upstream stores and may need to retry.
type customerTransferConsumerService struct {
	cfg  *domain.Config
	deps *deps
}

func newCustomerTransferConsumerService(cfg *domain.Config, d *deps) *customerTransferConsumerService {
	return &customerTransferConsumerService{cfg: cfg, deps: d}
}

func (s *customerTransferConsumerService) start(ctx context.Context) error {
	transfers := stubCustomerTransferClient{}
	processor := strategies.NewCustomerTransferImport(transfers)

	_ = usecases.NewGenericEntryConsumer(s.deps.logger, s.deps.entryRepo, processor)

	loop := s.deps.consumerLoop("acme-imports-customer-transfer-consumer", s.deps.logger)
	return loop.Start(ctx)
}

type stubCustomerTransferClient struct{}

func (stubCustomerTransferClient) TransferCustomer(_ context.Context, in entrycontent.CustomerTransferRow) (string, error) {
	return fmt.Sprintf("transfer:%s:%s->%s", in.CustomerExternalID, in.FromStoreID, in.ToStoreID), nil
}
