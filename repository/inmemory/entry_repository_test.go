package inmemory

import (
	"context"
	"testing"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
)

func TestEntryRepository_SaveAssignsIDAndTimestamps(t *testing.T) {
	r := NewEntryRepository()

	saved, err := r.Save(context.Background(), &domain.Entry{Status: domain.EntryStatusCreated})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if saved.ID == 0 {
		t.Error("expected non-zero ID")
	}
	if saved.CreatedAt.IsZero() || saved.UpdatedAt.IsZero() {
		t.Error("timestamps should be set on first save")
	}
}

func TestEntryRepository_UpdateStatusOverwritesAndPreservesUnsetFields(t *testing.T) {
	r := NewEntryRepository()

	saved, _ := r.Save(context.Background(), &domain.Entry{
		Status:       domain.EntryStatusCreated,
		ErrorDetails: "previous error",
	})

	patch := *saved
	patch.ErrorDetails = ""
	updated, err := r.UpdateStatus(context.Background(), &patch, domain.EntryStatusProcessing)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Status != domain.EntryStatusProcessing {
		t.Errorf("status: got %s, want processing", updated.Status)
	}
	if updated.ErrorDetails != "previous error" {
		t.Errorf("ErrorDetails should be preserved when patch is empty, got %q", updated.ErrorDetails)
	}
}

func TestEntryRepository_IncrementRetries(t *testing.T) {
	r := NewEntryRepository()
	saved, _ := r.Save(context.Background(), &domain.Entry{})

	for i := uint(1); i <= 3; i++ {
		got, err := r.IncrementRetries(context.Background(), saved)
		if err != nil {
			t.Fatalf("increment: %v", err)
		}
		if got.Retries != i {
			t.Errorf("after %d increments: got %d, want %d", i, got.Retries, i)
		}
	}
}

func TestEntryRepository_IsAlreadyProcessed(t *testing.T) {
	r := NewEntryRepository()

	a, _ := r.Save(context.Background(), &domain.Entry{
		Checksum: "books[xyz]",
		Status:   domain.EntryStatusSucceeded,
	})
	b, _ := r.Save(context.Background(), &domain.Entry{
		Checksum: "books[xyz]",
		Status:   domain.EntryStatusCreated,
	})

	if !r.IsAlreadyProcessed(context.Background(), b.ID, "books[xyz]") {
		t.Error("expected b to be flagged as already processed (a succeeded with the same checksum)")
	}
	if r.IsAlreadyProcessed(context.Background(), a.ID, "books[xyz]") {
		t.Error("self should never count as a duplicate")
	}
	if r.IsAlreadyProcessed(context.Background(), b.ID, "books[other]") {
		t.Error("different checksum must not count as a duplicate")
	}
}

func TestEntryRepository_ListInFlight(t *testing.T) {
	r := NewEntryRepository()

	_, _ = r.Save(context.Background(), &domain.Entry{FileID: 1, Status: domain.EntryStatusCreated})
	_, _ = r.Save(context.Background(), &domain.Entry{FileID: 1, Status: domain.EntryStatusProcessing})
	_, _ = r.Save(context.Background(), &domain.Entry{FileID: 1, Status: domain.EntryStatusWaiting})
	_, _ = r.Save(context.Background(), &domain.Entry{FileID: 1, Status: domain.EntryStatusSucceeded})
	_, _ = r.Save(context.Background(), &domain.Entry{FileID: 2, Status: domain.EntryStatusProcessing})

	got, err := r.ListInFlight(context.Background(), 1)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 3 {
		t.Errorf("len: got %d, want 3 (created+processing+waiting for file 1, excluding succeeded and other files)", len(got))
	}
}

func TestEntryRepository_CountByStatus(t *testing.T) {
	r := NewEntryRepository()

	for i := 0; i < 4; i++ {
		_, _ = r.Save(context.Background(), &domain.Entry{FileID: 1, Status: domain.EntryStatusSucceeded})
	}
	_, _ = r.Save(context.Background(), &domain.Entry{FileID: 1, Status: domain.EntryStatusFailedUnknown})

	got, err := r.CountByStatus(context.Background(), 1, domain.EntryStatusSucceeded)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if got != 4 {
		t.Errorf("count succeeded: got %d, want 4", got)
	}
}
