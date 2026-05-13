package files

import (
	"context"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/interfaces"
)

func TransitionToProcessing(
	ctx context.Context,
	repo interfaces.ImportFileRepository,
	f *domain.File,
) (*domain.File, error) {
	return repo.UpdateStatus(ctx, f, domain.FileStatusProcessing)
}

func TransitionToWaitingForEntries(
	ctx context.Context,
	repo interfaces.ImportFileRepository,
	f *domain.File,
) (*domain.File, error) {
	return repo.UpdateStatus(ctx, f, domain.FileStatusWaitingForEntries)
}

func TransitionToSucceeded(
	ctx context.Context,
	repo interfaces.ImportFileRepository,
	f *domain.File,
) (*domain.File, error) {
	return repo.UpdateStatus(ctx, f, domain.FileStatusSucceeded)
}

func TransitionToFailedUnknown(
	ctx context.Context,
	repo interfaces.ImportFileRepository,
	f *domain.File,
	cause error,
) (*domain.File, error) {
	if cause != nil {
		f.ErrorDetails = cause.Error()
	}
	return repo.UpdateStatus(ctx, f, domain.FileStatusFailedUnknown)
}

func TransitionToIgnored(
	ctx context.Context,
	repo interfaces.ImportFileRepository,
	f *domain.File,
	reason error,
) (*domain.File, error) {
	if reason != nil {
		f.ErrorDetails = reason.Error()
	}
	return repo.UpdateStatus(ctx, f, domain.FileStatusIgnored)
}
