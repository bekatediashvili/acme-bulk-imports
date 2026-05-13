// Package entries holds the status-transition helpers that every consumer
// must use when moving an Entry through its lifecycle. Centralising the
// transitions here keeps the rules consistent and gives us a single place to
// hang concerns like metrics, audit logging or retry accounting.
package entries

import (
	"context"
	"fmt"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/interfaces"
)

func TransitionStatusToProcessing(
	ctx context.Context,
	repo interfaces.ImportEntryRepository,
	e *domain.Entry,
) (*domain.Entry, error) {
	return repo.UpdateStatus(ctx, e, domain.EntryStatusProcessing)
}

func TransitionStatusToSucceeded(
	ctx context.Context,
	repo interfaces.ImportEntryRepository,
	e *domain.Entry,
) (*domain.Entry, error) {
	return repo.UpdateStatus(ctx, e, domain.EntryStatusSucceeded)
}

func TransitionStatusToFailure(
	ctx context.Context,
	repo interfaces.ImportEntryRepository,
	e *domain.Entry,
	cause error,
) (*domain.Entry, error) {
	if cause != nil {
		e.ErrorDetails = cause.Error()
	}
	if _, err := repo.IncrementRetries(ctx, e); err != nil {
		return e, fmt.Errorf("increment retries: %w", err)
	}
	return repo.UpdateStatus(ctx, e, domain.EntryStatusFailedUnknown)
}

func TransitionStatusToIgnored(
	ctx context.Context,
	repo interfaces.ImportEntryRepository,
	e *domain.Entry,
	reason error,
) (*domain.Entry, error) {
	if reason != nil {
		e.ErrorDetails = reason.Error()
	}
	return repo.UpdateStatus(ctx, e, domain.EntryStatusIgnored)
}

func TransitionStatusToWaiting(
	ctx context.Context,
	repo interfaces.ImportEntryRepository,
	e *domain.Entry,
) (*domain.Entry, error) {
	return repo.UpdateStatus(ctx, e, domain.EntryStatusWaiting)
}
