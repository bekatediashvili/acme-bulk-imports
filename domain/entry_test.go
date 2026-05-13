package domain

import (
	"strings"
	"testing"
)

func TestEntryStatusString(t *testing.T) {
	cases := map[EntryStatus]string{
		EntryStatusCreated:       "created",
		EntryStatusProcessing:    "processing",
		EntryStatusFailedUnknown: "failed-unknown",
		EntryStatusSucceeded:     "succeeded",
		EntryStatusIgnored:       "ignored",
		EntryStatusWaiting:       "waiting",
		EntryStatus("nope"):      "unknown-status",
	}
	for in, want := range cases {
		if got := in.String(); got != want {
			t.Errorf("status %q: got %q, want %q", in, got, want)
		}
	}
}

func TestEntryContentRoundtrip(t *testing.T) {
	type payload struct {
		ID    string `json:"id"`
		Count int    `json:"count"`
	}
	in := payload{ID: "abc", Count: 42}

	var c EntryContent
	encoded, err := c.Marshal(in)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var out payload
	if err := encoded.Unmarshal(&out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out != in {
		t.Errorf("roundtrip lost data: in=%+v out=%+v", in, out)
	}
}

func TestEntryCalculateChecksum(t *testing.T) {
	e1 := &Entry{Content: EntryContent(`{"isbn":"978-0"}`)}
	e2 := &Entry{Content: EntryContent(`{"isbn":"978-0"}`)}
	e3 := &Entry{Content: EntryContent(`{"isbn":"978-1"}`)}

	c1 := e1.CalculateChecksum(FileTypeBooksImport)
	c2 := e2.CalculateChecksum(FileTypeBooksImport)
	c3 := e3.CalculateChecksum(FileTypeBooksImport)
	c4 := e1.CalculateChecksum(FileTypeCustomersImport)

	if c1 != c2 {
		t.Error("identical content + type must produce identical checksums")
	}
	if c1 == c3 {
		t.Error("different content must produce different checksums")
	}
	if c1 == c4 {
		t.Error("different file types must produce different checksums (prefix)")
	}
	if !strings.HasPrefix(c1, string(FileTypeBooksImport)+"[") {
		t.Errorf("checksum %q missing file-type prefix", c1)
	}
}
