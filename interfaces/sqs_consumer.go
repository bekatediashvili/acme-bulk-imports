package interfaces

import "context"

// SQSConsumer is the run-loop primitive every per-type consumer plugs into. A
// real implementation polls AWS SQS and invokes Handle for every message; the
// in-memory implementation used in tests/CLI demos drives it directly.
type SQSConsumer interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}
