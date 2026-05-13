package interfaces

import (
	"context"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
)

type ImportFileRepository interface {
	GetByID(ctx context.Context, id uint) (*domain.File, error)
	Save(ctx context.Context, f *domain.File) (*domain.File, error)
	UpdateStatus(ctx context.Context, f *domain.File, status domain.FileStatus) (*domain.File, error)
	ListStuck(ctx context.Context, olderThanSeconds int64) ([]*domain.File, error)
}

// FileValidator is the cheap, fail-fast triage layer used by the file-breaker
// before any rows are emitted onto the per-type SNS topics.
type FileValidator interface {
	Validate(ctx context.Context, f *domain.File, header []string, sampleRow []string) error
}
