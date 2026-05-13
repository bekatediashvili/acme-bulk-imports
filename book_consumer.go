package main

import (
	"context"
	"fmt"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/domain/entrycontent"
	"github.com/bekatediashvili/acme-bulk-imports/interfaces/strategies"
	"github.com/bekatediashvili/acme-bulk-imports/usecases"
)

// bookConsumerService wires the GenericEntryConsumer with the books-import
// strategy. Every per-type consumer in this binary follows the same shape;
// only the strategy and upstream client differ. See ADR-0002 for the
// FileProcessor pattern that makes this possible.
type bookConsumerService struct {
	cfg  *domain.Config
	deps *deps
}

func newBookConsumerService(cfg *domain.Config, d *deps) *bookConsumerService {
	return &bookConsumerService{cfg: cfg, deps: d}
}

func (s *bookConsumerService) start(ctx context.Context) error {
	catalog := stubCatalogClient{}
	processor := strategies.NewBookImport(catalog)

	// In production the SQS loop would invoke handler.Handle(ctx, msg) for
	// every received message. Here we just keep the constructor in the call
	// graph so a reader can trace the wiring end-to-end.
	_ = usecases.NewGenericEntryConsumer(s.deps.logger, s.deps.entryRepo, processor)

	loop := s.deps.consumerLoop("acme-imports-book-consumer", s.deps.logger)
	return loop.Start(ctx)
}

type stubCatalogClient struct{}

func (stubCatalogClient) UpsertBook(_ context.Context, in entrycontent.BookRow) (string, error) {
	return fmt.Sprintf("book:%s", in.ISBN), nil
}
