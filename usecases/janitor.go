package usecases

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/interfaces"
	"github.com/bekatediashvili/acme-bulk-imports/usecases/entries"
	"github.com/bekatediashvili/acme-bulk-imports/usecases/files"
)

// Janitor enforces the "every process that starts must end" guarantee from
// ADR-0001. It periodically scans for files and entries that have been stuck
// in a non-terminal state past their TTL and force-transitions them to
// failed-unknown so dashboards never lie about an in-flight operation.
type Janitor struct {
	logger    *log.Logger
	fileRepo  interfaces.ImportFileRepository
	entryRepo interfaces.ImportEntryRepository

	StuckAfter time.Duration
	Tick       time.Duration
}

func NewJanitor(
	logger *log.Logger,
	fileRepo interfaces.ImportFileRepository,
	entryRepo interfaces.ImportEntryRepository,
) *Janitor {
	return &Janitor{
		logger:     logger,
		fileRepo:   fileRepo,
		entryRepo:  entryRepo,
		StuckAfter: 30 * time.Minute,
		Tick:       1 * time.Minute,
	}
}

func (j *Janitor) Start(ctx context.Context) error {
	t := time.NewTicker(j.Tick)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			if err := j.sweep(ctx); err != nil {
				j.logger.Printf("janitor: sweep error: %v", err)
			}
		}
	}
}

func (j *Janitor) sweep(ctx context.Context) error {
	stuckFiles, err := j.fileRepo.ListStuck(ctx, int64(j.StuckAfter.Seconds()))
	if err != nil {
		return err
	}
	for _, f := range stuckFiles {
		j.logger.Printf("janitor: force-failing stuck file id=%d type=%s", f.ID, f.Type)
		if _, ferr := files.TransitionToFailedUnknown(ctx, j.fileRepo, f, errors.New("stuck past TTL")); ferr != nil {
			j.logger.Printf("janitor: file transition failed id=%d: %v", f.ID, ferr)
			continue
		}

		inflight, ferr := j.entryRepo.ListInFlight(ctx, f.ID)
		if ferr != nil {
			j.logger.Printf("janitor: list in-flight entries failed file=%d: %v", f.ID, ferr)
			continue
		}
		for _, e := range inflight {
			if e.Status == domain.EntryStatusSucceeded || e.Status == domain.EntryStatusIgnored {
				continue
			}
			if _, eerr := entries.TransitionStatusToFailure(ctx, j.entryRepo, e, errors.New("janitor force-fail")); eerr != nil {
				j.logger.Printf("janitor: entry transition failed id=%d: %v", e.ID, eerr)
			}
		}
	}
	return nil
}
