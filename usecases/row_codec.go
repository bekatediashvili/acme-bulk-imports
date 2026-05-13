package usecases

import (
	"encoding/json"
	"fmt"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
)

// rowToContent zips a header + row into a JSON object stored on Entry.Content.
// Strategies later decode it into a typed struct from domain/entrycontent.
// Keeping the on-disk shape generic means new import types don't need a new
// table column.
func rowToContent(header, row []string) (domain.EntryContent, error) {
	if len(header) != len(row) {
		return "", fmt.Errorf("row width mismatch: header=%d row=%d", len(header), len(row))
	}
	obj := make(map[string]string, len(header))
	for i, h := range header {
		obj[h] = row[i]
	}
	bytes, err := json.Marshal(obj)
	if err != nil {
		return "", err
	}
	return domain.EntryContent(bytes), nil
}
