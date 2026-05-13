package main

import (
	"context"
	"errors"
	"log"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/interfaces"
	"github.com/bekatediashvili/acme-bulk-imports/repository/inmemory"
)

// deps groups the wiring shared by every consumer factory. In production each
// dependency is the real client (AWS SQS, MySQL repo, HTTP catalog client …);
// for the demo binary we use the in-memory implementations so it boots without
// any external service.
type deps struct {
	logger        *log.Logger
	entryRepo     interfaces.ImportEntryRepository
	fileRepo      interfaces.ImportFileRepository
	fileValidator interfaces.FileValidator
	dispatcher    EntryDispatcherStub
	consumerLoop  consumerLoopFactory
}

func newDeps(logger *log.Logger, _ *domain.Config) *deps {
	entryRepo := inmemory.NewEntryRepository()
	fileRepo := inmemory.NewFileRepository()
	return &deps{
		logger:        logger,
		entryRepo:     entryRepo,
		fileRepo:      fileRepo,
		fileValidator: noopValidator{},
		dispatcher:    EntryDispatcherStub{logger: logger},
		consumerLoop:  loggingConsumerLoop,
	}
}

// EntryDispatcherStub is a no-op implementation of usecases.EntryDispatcher
// used by the demo binary so the file-breaker can run without a real SNS
// topic. Production replaces it with an AWS SDK-backed implementation.
type EntryDispatcherStub struct{ logger *log.Logger }

func (d EntryDispatcherStub) Dispatch(_ context.Context, fileType domain.FileType, e *domain.Entry) error {
	d.logger.Printf("dispatch (stub): type=%s entry_id=%d row=%d", fileType, e.ID, e.FileRowNumber)
	return nil
}

type noopValidator struct{}

func (noopValidator) Validate(_ context.Context, _ *domain.File, header []string, _ []string) error {
	if len(header) == 0 {
		return errors.New("missing header")
	}
	return nil
}

// consumerLoopFactory produces an SQSConsumer that drives a Handle function.
// The demo provides a logging stub so the binary can boot end-to-end.
type consumerLoopFactory func(name string, logger *log.Logger) interfaces.SQSConsumer

func loggingConsumerLoop(name string, logger *log.Logger) interfaces.SQSConsumer {
	return &loggingConsumer{name: name, logger: logger}
}

type loggingConsumer struct {
	name   string
	logger *log.Logger
}

func (c *loggingConsumer) Start(ctx context.Context) error {
	c.logger.Printf("%s: started (no SQS configured, idling)", c.name)
	<-ctx.Done()
	return ctx.Err()
}

func (c *loggingConsumer) Stop(_ context.Context) error {
	c.logger.Printf("%s: stopped", c.name)
	return nil
}
