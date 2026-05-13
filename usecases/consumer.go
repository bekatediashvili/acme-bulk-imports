// Package usecases contains the GenericEntryConsumer — the single message
// handler shared by every per-type consumer (books, customers, orders, …).
//
// The pattern, captured in ADR-0002, is intentionally thin: the entrypoint
// pulls an SQS message, hydrates the Entry from the database, hands it to a
// FileProcessor implementation, and centralises the status transitions so
// every import type behaves identically with respect to retries, idempotency
// and observability.
package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/interfaces"
	"github.com/bekatediashvili/acme-bulk-imports/usecases/entries"
)

// FileProcessor is the only contract every per-type strategy must satisfy.
// Implementations live in interfaces/strategies.
type FileProcessor interface {
	Process(ctx context.Context, e *domain.Entry) (string, error)
	ShouldIgnoreRetries() bool
}

type GenericEntryConsumer struct {
	logger    *log.Logger
	entryRepo interfaces.ImportEntryRepository
	processor FileProcessor
}

func NewGenericEntryConsumer(
	logger *log.Logger,
	entryRepo interfaces.ImportEntryRepository,
	processor FileProcessor,
) *GenericEntryConsumer {
	return &GenericEntryConsumer{
		logger:    logger,
		entryRepo: entryRepo,
		processor: processor,
	}
}

func receiveMessage(
	ctx context.Context,
	msg domain.SQSMessage,
	entryRepo interfaces.ImportEntryRepository,
	shouldIgnoreRetries bool,
) (*domain.Entry, error) {
	snsMsg, err := msg.ParseSNSMessage()
	if err != nil {
		return nil, err
	}

	event := &domain.EntryImportEvent{}
	if err := json.NewDecoder(strings.NewReader(snsMsg.Message)).Decode(event); err != nil {
		return nil, err
	}
	if event.Message == nil || event.Message.Entry == nil {
		return nil, errors.New("entry import event has no entry")
	}

	entry, err := entryRepo.GetByID(ctx, event.Message.Entry.ID)
	if err != nil {
		return nil, err
	}

	entry, err = entries.TransitionStatusToProcessing(ctx, entryRepo, entry)
	if err != nil {
		return nil, err
	}

	if shouldIgnoreRetries && entryRepo.IsAlreadyProcessed(ctx, entry.ID, entry.Checksum) {
		_, transitionErr := entries.TransitionStatusToIgnored(
			ctx,
			entryRepo,
			entry,
			errors.New("entry already processed"),
		)
		return nil, transitionErr
	}

	return entry, nil
}

func (c *GenericEntryConsumer) Handle(ctx context.Context, msg domain.SQSMessage) error {
	c.logger.Printf("generic consumer: event received body=%q", msg.Body())

	shouldIgnoreRetries := c.processor.ShouldIgnoreRetries()

	entry, err := receiveMessage(ctx, msg, c.entryRepo, shouldIgnoreRetries)
	if entry == nil || err != nil {
		return err
	}

	ctx = context.WithValue(ctx, domain.CtxEntryChecksum, entry.Checksum)

	id, err := c.processor.Process(ctx, entry)
	if err != nil {
		_, transitionErr := entries.TransitionStatusToFailure(ctx, c.entryRepo, entry, err)
		if transitionErr != nil {
			return fmt.Errorf("processor=%w; transition=%v", err, transitionErr)
		}
		return err
	}

	entry.EntitiesCreated = id
	_, transitionErr := entries.TransitionStatusToSucceeded(ctx, c.entryRepo, entry)
	return transitionErr
}
