package validator

import (
	"errors"
	"testing"
)

func TestValidateHeader(t *testing.T) {
	schema := Schema{
		Required: []string{"isbn", "title"},
		Optional: []string{"language"},
	}

	t.Run("happy path", func(t *testing.T) {
		err := ValidateHeader(schema, []string{"isbn", "title", "language"})
		if err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})

	t.Run("missing required column", func(t *testing.T) {
		err := ValidateHeader(schema, []string{"isbn"})
		if !errors.Is(err, ErrMissingRequiredCol) {
			t.Errorf("expected ErrMissingRequiredCol, got %v", err)
		}
	})

	t.Run("unknown column", func(t *testing.T) {
		err := ValidateHeader(schema, []string{"isbn", "title", "rogue"})
		if !errors.Is(err, ErrUnknownColumns) {
			t.Errorf("expected ErrUnknownColumns, got %v", err)
		}
	})

	t.Run("empty header", func(t *testing.T) {
		err := ValidateHeader(schema, nil)
		if !errors.Is(err, ErrMissingHeader) {
			t.Errorf("expected ErrMissingHeader, got %v", err)
		}
	})

	t.Run("trims whitespace", func(t *testing.T) {
		err := ValidateHeader(schema, []string{"  isbn  ", "title"})
		if err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})
}
