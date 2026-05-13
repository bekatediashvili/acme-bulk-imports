package main

import (
	"context"
	"fmt"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/domain/entrycontent"
	"github.com/bekatediashvili/acme-bulk-imports/interfaces/strategies"
	"github.com/bekatediashvili/acme-bulk-imports/usecases"
)

type customerConsumerService struct {
	cfg  *domain.Config
	deps *deps
}

func newCustomerConsumerService(cfg *domain.Config, d *deps) *customerConsumerService {
	return &customerConsumerService{cfg: cfg, deps: d}
}

func (s *customerConsumerService) start(ctx context.Context) error {
	customers := stubCustomersClient{}
	processor := strategies.NewCustomerImport(customers)

	_ = usecases.NewGenericEntryConsumer(s.deps.logger, s.deps.entryRepo, processor)

	loop := s.deps.consumerLoop("acme-imports-customer-consumer", s.deps.logger)
	return loop.Start(ctx)
}

type stubCustomersClient struct{}

func (stubCustomersClient) UpsertCustomer(_ context.Context, in entrycontent.CustomerRow) (string, error) {
	return fmt.Sprintf("customer:%s", in.ExternalID), nil
}
