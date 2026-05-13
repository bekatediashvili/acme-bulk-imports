package usecases

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/repository/inmemory"
)

type recordingDispatcher struct {
	mu      sync.Mutex
	entries []*domain.Entry
	err     error
}

func (r *recordingDispatcher) Dispatch(_ context.Context, _ domain.FileType, e *domain.Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	r.entries = append(r.entries, e)
	return nil
}

type passingValidator struct{}

func (passingValidator) Validate(_ context.Context, _ *domain.File, _ []string, _ []string) error {
	return nil
}

type rejectingValidator struct{ err error }

func (v rejectingValidator) Validate(_ context.Context, _ *domain.File, _ []string, _ []string) error {
	return v.err
}

func newFile(t *testing.T, repo *inmemory.FileRepository) *domain.File {
	t.Helper()
	f := &domain.File{Name: "test.csv", Type: domain.FileTypeBooksImport, Status: domain.FileStatusCreated, StoreID: "store-a"}
	saved, err := repo.Save(context.Background(), f)
	if err != nil {
		t.Fatalf("save file: %v", err)
	}
	return saved
}

func TestFileBreaker_HappyPath(t *testing.T) {
	fileRepo := inmemory.NewFileRepository()
	entryRepo := inmemory.NewEntryRepository()
	dispatcher := &recordingDispatcher{}

	b := NewFileBreaker(quietLogger(), fileRepo, entryRepo, passingValidator{}, dispatcher)

	body := strings.NewReader(strings.Join([]string{
		"isbn,title,price_cents",
		"978-1,Go,1999",
		"978-2,Rust,2499",
		"978-3,Zig,1499",
	}, "\n"))

	file := newFile(t, fileRepo)

	if err := b.Break(context.Background(), file, body); err != nil {
		t.Fatalf("Break: %v", err)
	}

	stored, _ := fileRepo.GetByID(context.Background(), file.ID)
	if stored.Status != domain.FileStatusWaitingForEntries {
		t.Errorf("file status: got %s, want waiting-for-entries", stored.Status)
	}
	if stored.TotalEntries != 3 {
		t.Errorf("total entries: got %d, want 3", stored.TotalEntries)
	}
	if got := len(dispatcher.entries); got != 3 {
		t.Errorf("dispatched: got %d, want 3", got)
	}
	for _, e := range dispatcher.entries {
		if e.Checksum == "" {
			t.Error("dispatched entry missing checksum")
		}
		if e.Status != domain.EntryStatusCreated {
			t.Errorf("dispatched entry status: got %s, want created", e.Status)
		}
	}
}

func TestFileBreaker_HeaderValidationIgnoresFile(t *testing.T) {
	fileRepo := inmemory.NewFileRepository()
	entryRepo := inmemory.NewEntryRepository()
	dispatcher := &recordingDispatcher{}

	cause := errors.New("missing required column: isbn")
	b := NewFileBreaker(quietLogger(), fileRepo, entryRepo, rejectingValidator{err: cause}, dispatcher)

	body := strings.NewReader("title,price\nGo,1999\n")
	file := newFile(t, fileRepo)

	err := b.Break(context.Background(), file, body)
	if err != nil {
		t.Fatalf("Break should not surface the validation error (file is moved to ignored), got %v", err)
	}

	stored, _ := fileRepo.GetByID(context.Background(), file.ID)
	if stored.Status != domain.FileStatusIgnored {
		t.Errorf("file status: got %s, want ignored", stored.Status)
	}
	if !strings.Contains(stored.ErrorDetails, "isbn") {
		t.Errorf("error_details should record cause, got %q", stored.ErrorDetails)
	}
	if len(dispatcher.entries) != 0 {
		t.Errorf("dispatched entries: got %d, want 0 (file was rejected)", len(dispatcher.entries))
	}
}

func TestFileBreaker_DispatcherErrorFailsFile(t *testing.T) {
	fileRepo := inmemory.NewFileRepository()
	entryRepo := inmemory.NewEntryRepository()
	dispatcher := &recordingDispatcher{err: errors.New("sns down")}

	b := NewFileBreaker(quietLogger(), fileRepo, entryRepo, passingValidator{}, dispatcher)

	body := strings.NewReader("isbn,title\n978-1,Go\n")
	file := newFile(t, fileRepo)

	err := b.Break(context.Background(), file, body)
	if err == nil || !strings.Contains(err.Error(), "sns down") {
		t.Fatalf("expected sns-down error, got %v", err)
	}

	stored, _ := fileRepo.GetByID(context.Background(), file.ID)
	if stored.Status != domain.FileStatusFailedUnknown {
		t.Errorf("file status: got %s, want failed-unknown", stored.Status)
	}
}
