package interfaces

import (
	"context"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
)

// ImportEntryRepository captures every persistence concern around the per-row
// Entry. Consumers depend only on this interface so the storage backend can be
// swapped (in-memory for tests, MySQL/Postgres in production).
type ImportEntryRepository interface {
	GetByID(ctx context.Context, id uint) (*domain.Entry, error)
	Save(ctx context.Context, e *domain.Entry) (*domain.Entry, error)
	UpdateStatus(ctx context.Context, e *domain.Entry, status domain.EntryStatus) (*domain.Entry, error)
	IncrementRetries(ctx context.Context, e *domain.Entry) (*domain.Entry, error)
	IsAlreadyProcessed(ctx context.Context, entryID uint, checksum string) bool
	ListInFlight(ctx context.Context, fileID uint) (domain.Entries, error)
	CountByStatus(ctx context.Context, fileID uint, status domain.EntryStatus) (int, error)
}
