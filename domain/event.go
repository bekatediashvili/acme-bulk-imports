package domain

type ImportEvent string

const (
	ImportsEventFileSucceeded ImportEvent = "imports.events.file-succeeded"
	ImportsEventFileFailed    ImportEvent = "imports.events.file-failed"
	ImportsEventEntryCreated  ImportEvent = "imports.events.entry-created"
)

// SQSMessage is the minimal shape every consumer expects from the messaging
// layer. Real implementations (AWS SDK, in-memory test doubles, …) wrap their
// transport-specific types behind this interface.
type SQSMessage interface {
	ParseSNSMessage() (*SNSMessage, error)
	Body() string
	Ack() error
	Nack() error
}

type SNSMessage struct {
	MessageID string `json:"MessageId"`
	Topic     string `json:"TopicArn"`
	Message   string `json:"Message"`
}
