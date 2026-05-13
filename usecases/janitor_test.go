package usecases

import (
	"context"
	"testing"
	"time"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/repository/inmemory"
)

// reflect-style helper: backdate a file's UpdatedAt so ListStuck picks it up.
func backdate(repo *inmemory.FileRepository, id uint, by time.Duration) {
	f, _ := repo.GetByID(context.Background(), id)
	f.UpdatedAt = time.Now().Add(-by)
}

func TestJanitor_ForceFailsStuckFileAndItsInflightEntries(t *testing.T) {
	fileRepo := inmemory.NewFileRepository()
	entryRepo := inmemory.NewEntryRepository()

	stuck, _ := fileRepo.Save(context.Background(), &domain.File{
		Name:   "stuck.csv",
		Type:   domain.FileTypeBooksImport,
		Status: domain.FileStatusProcessing,
	})

	processing, _ := entryRepo.Save(context.Background(), &domain.Entry{
		FileID:  stuck.ID,
		Status:  domain.EntryStatusProcessing,
		Content: domain.EntryContent(`{}`),
	})
	succeeded, _ := entryRepo.Save(context.Background(), &domain.Entry{
		FileID:  stuck.ID,
		Status:  domain.EntryStatusSucceeded,
		Content: domain.EntryContent(`{}`),
	})

	backdate(fileRepo, stuck.ID, 2*time.Hour)

	j := NewJanitor(quietLogger(), fileRepo, entryRepo)
	if err := j.sweep(context.Background()); err != nil {
		t.Fatalf("sweep: %v", err)
	}

	gotFile, _ := fileRepo.GetByID(context.Background(), stuck.ID)
	if gotFile.Status != domain.FileStatusFailedUnknown {
		t.Errorf("file status: got %s, want failed-unknown", gotFile.Status)
	}

	gotProcessing, _ := entryRepo.GetByID(context.Background(), processing.ID)
	if gotProcessing.Status != domain.EntryStatusFailedUnknown {
		t.Errorf("in-flight entry status: got %s, want failed-unknown", gotProcessing.Status)
	}

	gotSucceeded, _ := entryRepo.GetByID(context.Background(), succeeded.ID)
	if gotSucceeded.Status != domain.EntryStatusSucceeded {
		t.Errorf("already-succeeded entry must be left alone, got %s", gotSucceeded.Status)
	}
}

func TestJanitor_LeavesFreshFilesAlone(t *testing.T) {
	fileRepo := inmemory.NewFileRepository()
	entryRepo := inmemory.NewEntryRepository()

	fresh, _ := fileRepo.Save(context.Background(), &domain.File{
		Name:   "fresh.csv",
		Type:   domain.FileTypeBooksImport,
		Status: domain.FileStatusProcessing,
	})

	j := NewJanitor(quietLogger(), fileRepo, entryRepo)
	if err := j.sweep(context.Background()); err != nil {
		t.Fatalf("sweep: %v", err)
	}

	got, _ := fileRepo.GetByID(context.Background(), fresh.ID)
	if got.Status != domain.FileStatusProcessing {
		t.Errorf("fresh file should not be touched, status got %s", got.Status)
	}
}
