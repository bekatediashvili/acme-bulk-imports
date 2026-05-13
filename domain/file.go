package domain

import "time"

type FileStatus string

const (
	FileStatusCreated           FileStatus = "files.status.created"
	FileStatusProcessing        FileStatus = "files.status.processing"
	FileStatusWaitingForEntries FileStatus = "files.status.processing-waiting-for-entries"
	FileStatusFailedUnknown     FileStatus = "files.status.failed-unknown"
	FileStatusSucceeded         FileStatus = "files.status.succeeded"
	FileStatusIgnored           FileStatus = "files.status.ignored"
)

type FileType string

const (
	FileTypeBooksImport               FileType = "files.type.books-import"
	FileTypeAuthorsImport             FileType = "files.type.authors-import"
	FileTypeCustomersImport           FileType = "files.type.customers-import"
	FileTypeOrdersImport              FileType = "files.type.orders-import"
	FileTypeInventoryAdjustmentImport FileType = "files.type.inventory-adjustment-import"
	FileTypePriceUpdateImport         FileType = "files.type.price-update-import"
	FileTypeCustomerTransferImport    FileType = "files.type.customer-transfer-import"
)

type File struct {
	ID           uint
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Size         int64
	TotalEntries int
	StoreID      string
	ErrorDetails string
	Name         string
	UploadedBy   string
	Checksum     string
	Type         FileType
	Status       FileStatus
	Path         string
}

type FileStatusTransitionHistory struct {
	ID         uint
	CreatedAt  time.Time
	FileID     uint
	FromStatus FileStatus
	ToStatus   FileStatus
}

func NewFileStatusTransitionHistory(file *File, newStatus FileStatus) *FileStatusTransitionHistory {
	return &FileStatusTransitionHistory{
		FromStatus: file.Status,
		ToStatus:   newStatus,
		FileID:     file.ID,
	}
}

func (t FileType) IsMultiStoreSupported() bool {
	return t == FileTypeCustomerTransferImport
}

type FileProcessedEvent struct {
	Type    ImportEvent               `json:"type"`
	Message FileProcessedEventMessage `json:"message"`
}

type FileProcessedEventMessage struct {
	ID     uint       `json:"id"`
	Status FileStatus `json:"status"`
}

func NewFileSucceededEvent(file *File) FileProcessedEvent {
	return FileProcessedEvent{
		Type: ImportsEventFileSucceeded,
		Message: FileProcessedEventMessage{
			Status: file.Status,
			ID:     file.ID,
		},
	}
}

func NewFileFailedEvent(file *File) FileProcessedEvent {
	return FileProcessedEvent{
		Type: ImportsEventFileFailed,
		Message: FileProcessedEventMessage{
			Status: file.Status,
			ID:     file.ID,
		},
	}
}
