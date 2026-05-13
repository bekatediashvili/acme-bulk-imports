package main

import (
	"context"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
)

// outputsConsumerService is the post-processing runtime that reads file-level
// success/failure events emitted by the per-type consumers and forwards them
// to Slack and S3 (success summaries, failure CSVs). Kept here as a stub so
// the runtime mapping in main.go is exhaustive.
type outputsConsumerService struct {
	cfg  *domain.Config
	deps *deps
}

func newOutputsConsumerService(cfg *domain.Config, d *deps) *outputsConsumerService {
	return &outputsConsumerService{cfg: cfg, deps: d}
}

func (s *outputsConsumerService) start(ctx context.Context) error {
	loop := s.deps.consumerLoop("acme-imports-outputs-consumer", s.deps.logger)
	return loop.Start(ctx)
}
