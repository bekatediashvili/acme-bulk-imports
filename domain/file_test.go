package domain

import "testing"

func TestFileTypeIsMultiStoreSupported(t *testing.T) {
	cases := map[FileType]bool{
		FileTypeCustomerTransferImport: true,
		FileTypeBooksImport:            false,
		FileTypeCustomersImport:        false,
		FileTypeOrdersImport:           false,
	}
	for ft, want := range cases {
		if got := ft.IsMultiStoreSupported(); got != want {
			t.Errorf("IsMultiStoreSupported(%s): got %v, want %v", ft, got, want)
		}
	}
}

func TestNewFileSucceededEvent(t *testing.T) {
	f := &File{ID: 7, Status: FileStatusSucceeded}
	ev := NewFileSucceededEvent(f)
	if ev.Type != ImportsEventFileSucceeded {
		t.Errorf("type: got %s, want %s", ev.Type, ImportsEventFileSucceeded)
	}
	if ev.Message.ID != 7 {
		t.Errorf("id: got %d, want 7", ev.Message.ID)
	}
	if ev.Message.Status != FileStatusSucceeded {
		t.Errorf("status: got %s, want %s", ev.Message.Status, FileStatusSucceeded)
	}
}

func TestNewFileFailedEvent(t *testing.T) {
	f := &File{ID: 9, Status: FileStatusFailedUnknown}
	ev := NewFileFailedEvent(f)
	if ev.Type != ImportsEventFileFailed {
		t.Errorf("type: got %s, want %s", ev.Type, ImportsEventFileFailed)
	}
	if ev.Message.Status != FileStatusFailedUnknown {
		t.Errorf("status: got %s, want %s", ev.Message.Status, FileStatusFailedUnknown)
	}
}

func TestNewFileStatusTransitionHistory(t *testing.T) {
	f := &File{ID: 3, Status: FileStatusProcessing}
	h := NewFileStatusTransitionHistory(f, FileStatusSucceeded)
	if h.FileID != 3 {
		t.Errorf("FileID: got %d, want 3", h.FileID)
	}
	if h.FromStatus != FileStatusProcessing {
		t.Errorf("FromStatus: got %s, want %s", h.FromStatus, FileStatusProcessing)
	}
	if h.ToStatus != FileStatusSucceeded {
		t.Errorf("ToStatus: got %s, want %s", h.ToStatus, FileStatusSucceeded)
	}
}
