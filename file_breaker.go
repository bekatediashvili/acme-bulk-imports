package main

import (
	"context"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/usecases"
)

// fileBreakerService runs the upload pipeline: read the CSV, validate the
// header, persist one Entry per row and dispatch an EntryImportEvent for each.
// It is its own runtime so it can be scaled independently of the per-type
// consumers — bursty uploads should not back-pressure the steady SNS flow.
type fileBreakerService struct {
	cfg  *domain.Config
	deps *deps
}

func newFileBreakerService(cfg *domain.Config, d *deps) *fileBreakerService {
	return &fileBreakerService{cfg: cfg, deps: d}
}

func (s *fileBreakerService) start(ctx context.Context) error {
	_ = usecases.NewFileBreaker(
		s.deps.logger,
		s.deps.fileRepo,
		s.deps.entryRepo,
		s.deps.fileValidator,
		s.deps.dispatcher,
	)

	loop := s.deps.consumerLoop("acme-imports-file-breaker", s.deps.logger)
	return loop.Start(ctx)
}
