package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"strings"
	"testing"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/repository/inmemory"
)

// fakeMessage is a minimal in-memory SQSMessage useful in tests; it carries
// the SNS-shaped JSON the real consumer expects.
type fakeMessage struct {
	body string
}

func (m fakeMessage) Body() string { return m.body }
func (m fakeMessage) Ack() error   { return nil }
func (m fakeMessage) Nack() error  { return nil }

func (m fakeMessage) ParseSNSMessage() (*domain.SNSMessage, error) {
	return &domain.SNSMessage{MessageID: "test-1", Message: m.body}, nil
}

func wrapEntryEvent(t *testing.T, fileType domain.FileType, entry *domain.Entry) string {
	t.Helper()
	ev := domain.EntryImportEvent{
		Type:    fileType,
		Message: &domain.EntryImportEventMessage{Entry: entry},
	}
	b, err := json.Marshal(ev)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	return string(b)
}

type fakeProcessor struct {
	id            string
	err           error
	ignoreRetries bool
	called        int
}

func (p *fakeProcessor) Process(_ context.Context, _ *domain.Entry) (string, error) {
	p.called++
	return p.id, p.err
}

func (p *fakeProcessor) ShouldIgnoreRetries() bool { return p.ignoreRetries }

func quietLogger() *log.Logger { return log.New(io.Discard, "", 0) }

func saveTestEntry(t *testing.T, repo *inmemory.EntryRepository, content string) *domain.Entry {
	t.Helper()
	e := &domain.Entry{
		Content: domain.EntryContent(content),
		Status:  domain.EntryStatusCreated,
	}
	e.Checksum = e.CalculateChecksum(domain.FileTypeBooksImport)
	saved, err := repo.Save(context.Background(), e)
	if err != nil {
		t.Fatalf("save entry: %v", err)
	}
	return saved
}

func TestGenericEntryConsumer_HappyPath(t *testing.T) {
	repo := inmemory.NewEntryRepository()
	entry := saveTestEntry(t, repo, `{"isbn":"978-1"}`)

	processor := &fakeProcessor{id: "book-42", ignoreRetries: true}
	c := NewGenericEntryConsumer(quietLogger(), repo, processor)

	msg := fakeMessage{body: wrapEntryEvent(t, domain.FileTypeBooksImport, entry)}

	if err := c.Handle(context.Background(), msg); err != nil {
		t.Fatalf("Handle: %v", err)
	}

	stored, _ := repo.GetByID(context.Background(), entry.ID)
	if stored.Status != domain.EntryStatusSucceeded {
		t.Errorf("status: got %s, want succeeded", stored.Status)
	}
	if stored.EntitiesCreated != "book-42" {
		t.Errorf("EntitiesCreated: got %q, want %q", stored.EntitiesCreated, "book-42")
	}
	if processor.called != 1 {
		t.Errorf("processor called %d times, want 1", processor.called)
	}
}

func TestGenericEntryConsumer_FailureTransitionsAndIncrementsRetries(t *testing.T) {
	repo := inmemory.NewEntryRepository()
	entry := saveTestEntry(t, repo, `{"isbn":"978-1"}`)

	processor := &fakeProcessor{err: errors.New("503 from upstream"), ignoreRetries: true}
	c := NewGenericEntryConsumer(quietLogger(), repo, processor)

	msg := fakeMessage{body: wrapEntryEvent(t, domain.FileTypeBooksImport, entry)}

	err := c.Handle(context.Background(), msg)
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("expected wrapped 503 error, got %v", err)
	}

	stored, _ := repo.GetByID(context.Background(), entry.ID)
	if stored.Status != domain.EntryStatusFailedUnknown {
		t.Errorf("status: got %s, want failed-unknown", stored.Status)
	}
	if stored.Retries != 1 {
		t.Errorf("retries: got %d, want 1", stored.Retries)
	}
	if !strings.Contains(stored.ErrorDetails, "503") {
		t.Errorf("error_details should record cause, got %q", stored.ErrorDetails)
	}
}

func TestGenericEntryConsumer_IdempotencySkipsAlreadyProcessed(t *testing.T) {
	repo := inmemory.NewEntryRepository()

	already := &domain.Entry{Content: domain.EntryContent(`{"isbn":"978-1"}`), Status: domain.EntryStatusSucceeded}
	already.Checksum = already.CalculateChecksum(domain.FileTypeBooksImport)
	if _, err := repo.Save(context.Background(), already); err != nil {
		t.Fatalf("seed already-processed entry: %v", err)
	}

	dup := saveTestEntry(t, repo, `{"isbn":"978-1"}`)

	processor := &fakeProcessor{id: "should-not-run", ignoreRetries: true}
	c := NewGenericEntryConsumer(quietLogger(), repo, processor)

	msg := fakeMessage{body: wrapEntryEvent(t, domain.FileTypeBooksImport, dup)}

	if err := c.Handle(context.Background(), msg); err != nil {
		t.Fatalf("Handle: %v", err)
	}

	stored, _ := repo.GetByID(context.Background(), dup.ID)
	if stored.Status != domain.EntryStatusIgnored {
		t.Errorf("dup status: got %s, want ignored", stored.Status)
	}
	if processor.called != 0 {
		t.Errorf("processor was called for an idempotent duplicate (%d times)", processor.called)
	}
}

func TestGenericEntryConsumer_MutatingStrategyRunsEvenIfChecksumMatches(t *testing.T) {
	repo := inmemory.NewEntryRepository()

	already := &domain.Entry{Content: domain.EntryContent(`{"customer":"x"}`), Status: domain.EntryStatusSucceeded}
	already.Checksum = already.CalculateChecksum(domain.FileTypeCustomerTransferImport)
	if _, err := repo.Save(context.Background(), already); err != nil {
		t.Fatalf("seed: %v", err)
	}

	dup := &domain.Entry{
		Content: domain.EntryContent(`{"customer":"x"}`),
		Status:  domain.EntryStatusCreated,
	}
	dup.Checksum = dup.CalculateChecksum(domain.FileTypeCustomerTransferImport)
	saved, _ := repo.Save(context.Background(), dup)

	processor := &fakeProcessor{id: "transfer-7", ignoreRetries: false}
	c := NewGenericEntryConsumer(quietLogger(), repo, processor)

	msg := fakeMessage{body: wrapEntryEvent(t, domain.FileTypeCustomerTransferImport, saved)}

	if err := c.Handle(context.Background(), msg); err != nil {
		t.Fatalf("Handle: %v", err)
	}

	stored, _ := repo.GetByID(context.Background(), saved.ID)
	if stored.Status != domain.EntryStatusSucceeded {
		t.Errorf("status: got %s, want succeeded (mutating strategy ignores idempotency short-circuit)", stored.Status)
	}
	if processor.called != 1 {
		t.Errorf("processor called %d times, want 1", processor.called)
	}
}
