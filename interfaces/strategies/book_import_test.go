package strategies

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/domain/entrycontent"
)

type fakeCatalog struct {
	called bool
	in     entrycontent.BookRow
	id     string
	err    error
}

func (f *fakeCatalog) UpsertBook(_ context.Context, in entrycontent.BookRow) (string, error) {
	f.called = true
	f.in = in
	return f.id, f.err
}

func mustEntry(t *testing.T, payload interface{}) *domain.Entry {
	t.Helper()
	var c domain.EntryContent
	encoded, err := c.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return &domain.Entry{Content: encoded}
}

func TestBookImport_HappyPath(t *testing.T) {
	catalog := &fakeCatalog{id: "book-42"}
	s := NewBookImport(catalog)

	entry := mustEntry(t, entrycontent.BookRow{
		ISBN: "978-1", Title: "Go", PriceCents: 1999, Currency: "EUR",
	})

	id, err := s.Process(context.Background(), entry)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if id != "book-42" {
		t.Errorf("id: got %q, want %q", id, "book-42")
	}
	if !catalog.called {
		t.Error("catalog.UpsertBook was not called")
	}
	if catalog.in.ISBN != "978-1" {
		t.Errorf("isbn forwarded incorrectly: %q", catalog.in.ISBN)
	}
}

func TestBookImport_ValidatesISBN(t *testing.T) {
	s := NewBookImport(&fakeCatalog{})
	entry := mustEntry(t, entrycontent.BookRow{Title: "no isbn"})

	_, err := s.Process(context.Background(), entry)
	if err == nil || !strings.Contains(err.Error(), "isbn") {
		t.Errorf("expected isbn validation error, got %v", err)
	}
}

func TestBookImport_RejectsNegativePrice(t *testing.T) {
	s := NewBookImport(&fakeCatalog{})
	entry := mustEntry(t, entrycontent.BookRow{ISBN: "978-1", PriceCents: -1})

	_, err := s.Process(context.Background(), entry)
	if err == nil || !strings.Contains(err.Error(), "price") {
		t.Errorf("expected price validation error, got %v", err)
	}
}

func TestBookImport_PropagatesUpstreamError(t *testing.T) {
	catalog := &fakeCatalog{err: errors.New("503")}
	s := NewBookImport(catalog)
	entry := mustEntry(t, entrycontent.BookRow{ISBN: "978-1", PriceCents: 100})

	_, err := s.Process(context.Background(), entry)
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Errorf("expected wrapped 503 error, got %v", err)
	}
}

func TestBookImport_IgnoresRetries(t *testing.T) {
	s := NewBookImport(&fakeCatalog{})
	if !s.ShouldIgnoreRetries() {
		t.Error("books are insert-only and must short-circuit on idempotency hits")
	}
}
