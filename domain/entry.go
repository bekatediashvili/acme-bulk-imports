package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

type EntryStatus string

const (
	EntryStatusCreated       EntryStatus = "entries.status.created"
	EntryStatusProcessing    EntryStatus = "entries.status.processing"
	EntryStatusFailedUnknown EntryStatus = "entries.status.failed-unknown"
	EntryStatusSucceeded     EntryStatus = "entries.status.succeeded"
	EntryStatusIgnored       EntryStatus = "entries.status.ignored"
	EntryStatusWaiting       EntryStatus = "entries.status.waiting"
)

func (e EntryStatus) String() string {
	switch e {
	case EntryStatusCreated:
		return "created"
	case EntryStatusProcessing:
		return "processing"
	case EntryStatusFailedUnknown:
		return "failed-unknown"
	case EntryStatusSucceeded:
		return "succeeded"
	case EntryStatusIgnored:
		return "ignored"
	case EntryStatusWaiting:
		return "waiting"
	default:
		return "unknown-status"
	}
}

type EntryContent string

type EntryOutput string

type Entries []*Entry

type Entry struct {
	ID               uint
	CreatedAt        time.Time
	UpdatedAt        time.Time
	FileID           uint
	FileRowNumber    int
	UniqueIdentifier string
	EntitiesCreated  string
	ErrorDetails     string
	Checksum         string
	Content          EntryContent
	Status           EntryStatus
	Retries          uint
	Output           EntryOutput
}

func (e EntryContent) Unmarshal(out interface{}) error {
	return json.Unmarshal([]byte(e), out)
}

func (e *EntryContent) Marshal(in interface{}) (EntryContent, error) {
	bytes, err := json.Marshal(in)
	if err != nil {
		return EntryContent(""), err
	}
	return EntryContent(bytes), nil
}

func (e EntryOutput) Unmarshal(out interface{}) error {
	return json.Unmarshal([]byte(e), out)
}

// CalculateChecksum builds a stable identifier for the row content. Using the
// FileType as a prefix means the same row uploaded under a different import
// type is intentionally treated as a fresh entry (different domain semantics).
func (e *Entry) CalculateChecksum(fileType FileType) string {
	hasher := sha256.New()
	_, _ = hasher.Write([]byte(e.Content))
	return fmt.Sprintf("%s[%s]", fileType, hex.EncodeToString(hasher.Sum(nil)))
}

type EntryImportEvent struct {
	Type    FileType                 `json:"type"`
	Message *EntryImportEventMessage `json:"message"`
}

type EntryImportEventMessage struct {
	Entry *Entry `json:"entry"`
}
