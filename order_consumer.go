package main

import (
	"context"
	"fmt"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/domain/entrycontent"
	"github.com/bekatediashvili/acme-bulk-imports/interfaces/strategies"
	"github.com/bekatediashvili/acme-bulk-imports/usecases"
)

type orderConsumerService struct {
	cfg  *domain.Config
	deps *deps
}

func newOrderConsumerService(cfg *domain.Config, d *deps) *orderConsumerService {
	return &orderConsumerService{cfg: cfg, deps: d}
}

func (s *orderConsumerService) start(ctx context.Context) error {
	orders := stubOrdersClient{}
	processor := strategies.NewOrderImport(orders)

	_ = usecases.NewGenericEntryConsumer(s.deps.logger, s.deps.entryRepo, processor)

	loop := s.deps.consumerLoop("acme-imports-order-consumer", s.deps.logger)
	return loop.Start(ctx)
}

type stubOrdersClient struct{}

func (stubOrdersClient) CreateOrder(_ context.Context, in entrycontent.OrderRow) (string, error) {
	return fmt.Sprintf("order:%s", in.ExternalID), nil
}
