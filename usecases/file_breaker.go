package usecases

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
	"github.com/bekatediashvili/acme-bulk-imports/interfaces"
	"github.com/bekatediashvili/acme-bulk-imports/usecases/files"
)

// EntryDispatcher knows how to push a single Entry onto the right SNS topic.
// Production wires this to the AWS SDK; tests pass a fake.
type EntryDispatcher interface {
	Dispatch(ctx context.Context, fileType domain.FileType, e *domain.Entry) error
}

// FileBreaker reads a CSV upload, validates the header, persists one Entry per
// row and dispatches an EntryImportEvent for each. If the header validation
// fails the file is short-circuited to the "ignored" terminal state — exactly
// the "fail fast on simple errors" guarantee that ADR-0001 promises.
type FileBreaker struct {
	logger     *log.Logger
	fileRepo   interfaces.ImportFileRepository
	entryRepo  interfaces.ImportEntryRepository
	validator  interfaces.FileValidator
	dispatcher EntryDispatcher
}

func NewFileBreaker(
	logger *log.Logger,
	fileRepo interfaces.ImportFileRepository,
	entryRepo interfaces.ImportEntryRepository,
	validator interfaces.FileValidator,
	dispatcher EntryDispatcher,
) *FileBreaker {
	return &FileBreaker{
		logger:     logger,
		fileRepo:   fileRepo,
		entryRepo:  entryRepo,
		validator:  validator,
		dispatcher: dispatcher,
	}
}

func (b *FileBreaker) Break(ctx context.Context, file *domain.File, body io.Reader) error {
	if file == nil {
		return errors.New("file is nil")
	}

	reader := csv.NewReader(body)
	header, err := reader.Read()
	if err != nil {
		return b.fail(ctx, file, fmt.Errorf("read header: %w", err))
	}

	firstRow, err := reader.Read()
	if err != nil && !errors.Is(err, io.EOF) {
		return b.fail(ctx, file, fmt.Errorf("read first row: %w", err))
	}

	if err := b.validator.Validate(ctx, file, header, firstRow); err != nil {
		_, ignErr := files.TransitionToIgnored(ctx, b.fileRepo, file, err)
		return ignErr
	}

	if _, err := files.TransitionToProcessing(ctx, b.fileRepo, file); err != nil {
		return err
	}

	rowNumber := 1
	if firstRow != nil {
		if err := b.emit(ctx, file, header, firstRow, rowNumber); err != nil {
			return b.fail(ctx, file, err)
		}
	}

	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return b.fail(ctx, file, fmt.Errorf("read row %d: %w", rowNumber+1, err))
		}
		rowNumber++
		if err := b.emit(ctx, file, header, row, rowNumber); err != nil {
			return b.fail(ctx, file, err)
		}
	}

	file.TotalEntries = rowNumber
	if _, err := files.TransitionToWaitingForEntries(ctx, b.fileRepo, file); err != nil {
		return err
	}
	b.logger.Printf("file_breaker: dispatched %d entries for file_id=%d type=%s", rowNumber, file.ID, file.Type)
	return nil
}

func (b *FileBreaker) emit(ctx context.Context, file *domain.File, header, row []string, rowNumber int) error {
	content, err := rowToContent(header, row)
	if err != nil {
		return err
	}

	entry := &domain.Entry{
		FileID:        file.ID,
		FileRowNumber: rowNumber,
		Content:       content,
		Status:        domain.EntryStatusCreated,
	}
	entry.Checksum = entry.CalculateChecksum(file.Type)

	saved, err := b.entryRepo.Save(ctx, entry)
	if err != nil {
		return fmt.Errorf("persist entry row=%d: %w", rowNumber, err)
	}

	return b.dispatcher.Dispatch(ctx, file.Type, saved)
}

func (b *FileBreaker) fail(ctx context.Context, file *domain.File, cause error) error {
	_, transitionErr := files.TransitionToFailedUnknown(ctx, b.fileRepo, file, cause)
	if transitionErr != nil {
		return fmt.Errorf("cause=%w; transition=%v", cause, transitionErr)
	}
	return cause
}
