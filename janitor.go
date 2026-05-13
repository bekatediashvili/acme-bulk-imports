package main

import (
	"context"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/usecases"
)

type janitorService struct {
	cfg  *domain.Config
	deps *deps
}

func newJanitorService(cfg *domain.Config, d *deps) *janitorService {
	return &janitorService{cfg: cfg, deps: d}
}

func (s *janitorService) start(ctx context.Context) error {
	j := usecases.NewJanitor(s.deps.logger, s.deps.fileRepo, s.deps.entryRepo)
	return j.Start(ctx)
}
