// Package inmemory provides repository implementations backed by in-process
// maps. They exist so the demo and tests can run without a database; the
// interfaces in /interfaces are the real contract any production storage
// (MySQL, Postgres, …) must satisfy.
package inmemory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
)

type EntryRepository struct {
	mu      sync.Mutex
	nextID  uint
	entries map[uint]*domain.Entry
}

func NewEntryRepository() *EntryRepository {
	return &EntryRepository{entries: map[uint]*domain.Entry{}}
}

func (r *EntryRepository) GetByID(_ context.Context, id uint) (*domain.Entry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.entries[id]
	if !ok {
		return nil, fmt.Errorf("entry %d not found", id)
	}
	return e, nil
}

func (r *EntryRepository) Save(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e.ID == 0 {
		r.nextID++
		e.ID = r.nextID
		e.CreatedAt = time.Now()
	}
	e.UpdatedAt = time.Now()
	r.entries[e.ID] = e
	return e, nil
}

func (r *EntryRepository) UpdateStatus(_ context.Context, e *domain.Entry, status domain.EntryStatus) (*domain.Entry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored, ok := r.entries[e.ID]
	if !ok {
		return nil, fmt.Errorf("entry %d not found", e.ID)
	}
	stored.Status = status
	stored.UpdatedAt = time.Now()
	if e.ErrorDetails != "" {
		stored.ErrorDetails = e.ErrorDetails
	}
	if e.EntitiesCreated != "" {
		stored.EntitiesCreated = e.EntitiesCreated
	}
	return stored, nil
}

func (r *EntryRepository) IncrementRetries(_ context.Context, e *domain.Entry) (*domain.Entry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored, ok := r.entries[e.ID]
	if !ok {
		return nil, fmt.Errorf("entry %d not found", e.ID)
	}
	stored.Retries++
	stored.UpdatedAt = time.Now()
	return stored, nil
}

func (r *EntryRepository) IsAlreadyProcessed(_ context.Context, entryID uint, checksum string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, stored := range r.entries {
		if id == entryID {
			continue
		}
		if stored.Checksum == checksum && stored.Status == domain.EntryStatusSucceeded {
			return true
		}
	}
	return false
}

func (r *EntryRepository) ListInFlight(_ context.Context, fileID uint) (domain.Entries, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := domain.Entries{}
	for _, e := range r.entries {
		if e.FileID != fileID {
			continue
		}
		switch e.Status {
		case domain.EntryStatusCreated, domain.EntryStatusProcessing, domain.EntryStatusWaiting:
			out = append(out, e)
		}
	}
	return out, nil
}

func (r *EntryRepository) CountByStatus(_ context.Context, fileID uint, status domain.EntryStatus) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, e := range r.entries {
		if e.FileID == fileID && e.Status == status {
			count++
		}
	}
	return count, nil
}
