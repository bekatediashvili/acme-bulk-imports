package inmemory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
)

type FileRepository struct {
	mu     sync.Mutex
	nextID uint
	files  map[uint]*domain.File
}

func NewFileRepository() *FileRepository {
	return &FileRepository{files: map[uint]*domain.File{}}
}

func (r *FileRepository) GetByID(_ context.Context, id uint) (*domain.File, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f, ok := r.files[id]
	if !ok {
		return nil, fmt.Errorf("file %d not found", id)
	}
	return f, nil
}

func (r *FileRepository) Save(_ context.Context, f *domain.File) (*domain.File, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if f.ID == 0 {
		r.nextID++
		f.ID = r.nextID
		f.CreatedAt = time.Now()
	}
	f.UpdatedAt = time.Now()
	r.files[f.ID] = f
	return f, nil
}

func (r *FileRepository) UpdateStatus(_ context.Context, f *domain.File, status domain.FileStatus) (*domain.File, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored, ok := r.files[f.ID]
	if !ok {
		return nil, fmt.Errorf("file %d not found", f.ID)
	}
	stored.Status = status
	stored.UpdatedAt = time.Now()
	if f.ErrorDetails != "" {
		stored.ErrorDetails = f.ErrorDetails
	}
	if f.TotalEntries > 0 {
		stored.TotalEntries = f.TotalEntries
	}
	return stored, nil
}

func (r *FileRepository) ListStuck(_ context.Context, olderThanSeconds int64) ([]*domain.File, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cutoff := time.Now().Add(-time.Duration(olderThanSeconds) * time.Second)
	out := []*domain.File{}
	for _, f := range r.files {
		switch f.Status {
		case domain.FileStatusProcessing, domain.FileStatusWaitingForEntries:
			if f.UpdatedAt.Before(cutoff) {
				out = append(out, f)
			}
		}
	}
	return out, nil
}
