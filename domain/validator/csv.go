// Package validator provides cheap, file-level validation primitives that the
// file-breaker uses to triage uploads before any rows are dispatched.
package validator

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrEmptyFile          = errors.New("file is empty")
	ErrMissingHeader      = errors.New("file is missing a header row")
	ErrUnknownColumns     = errors.New("file contains columns not declared in the schema")
	ErrMissingRequiredCol = errors.New("file is missing one or more required columns")
)

// Schema describes the column shape a particular FileType expects.
type Schema struct {
	Required []string
	Optional []string
}

// ValidateHeader returns nil if every column in the header is known and every
// required column is present. The returned error wraps the sentinel error so
// callers can use errors.Is for branching.
func ValidateHeader(schema Schema, header []string) error {
	if len(header) == 0 {
		return ErrMissingHeader
	}

	known := map[string]bool{}
	for _, c := range schema.Required {
		known[c] = true
	}
	for _, c := range schema.Optional {
		known[c] = true
	}

	var unknown []string
	seen := map[string]bool{}
	for _, h := range header {
		h = strings.TrimSpace(h)
		seen[h] = true
		if !known[h] {
			unknown = append(unknown, h)
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("%w: %s", ErrUnknownColumns, strings.Join(unknown, ", "))
	}

	var missing []string
	for _, r := range schema.Required {
		if !seen[r] {
			missing = append(missing, r)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w: %s", ErrMissingRequiredCol, strings.Join(missing, ", "))
	}

	return nil
}
