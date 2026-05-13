package strategies

import (
	"context"
	"strings"
	"testing"

	"github.com/bekatediashvili/acme-bulk-imports/domain/entrycontent"
)

type fakeTransfers struct {
	called bool
	id     string
	err    error
}

func (f *fakeTransfers) TransferCustomer(_ context.Context, _ entrycontent.CustomerTransferRow) (string, error) {
	f.called = true
	return f.id, f.err
}

func TestCustomerTransfer_DoesNotIgnoreRetries(t *testing.T) {
	s := NewCustomerTransferImport(&fakeTransfers{})
	if s.ShouldIgnoreRetries() {
		t.Error("mutating strategies must NOT short-circuit on a checksum hit (see ADR-0003)")
	}
}

func TestCustomerTransfer_RejectsSameStore(t *testing.T) {
	s := NewCustomerTransferImport(&fakeTransfers{})
	entry := mustEntry(t, entrycontent.CustomerTransferRow{
		CustomerExternalID: "ext-1",
		FromStoreID:        "store-a",
		ToStoreID:          "store-a",
	})

	_, err := s.Process(context.Background(), entry)
	if err == nil || !strings.Contains(err.Error(), "must differ") {
		t.Errorf("expected same-store rejection, got %v", err)
	}
}

func TestCustomerTransfer_RequiresAllFields(t *testing.T) {
	s := NewCustomerTransferImport(&fakeTransfers{})

	cases := []struct {
		name string
		row  entrycontent.CustomerTransferRow
		want string
	}{
		{"missing external id", entrycontent.CustomerTransferRow{FromStoreID: "a", ToStoreID: "b"}, "customer_external_id"},
		{"missing from store", entrycontent.CustomerTransferRow{CustomerExternalID: "x", ToStoreID: "b"}, "from_store_id"},
		{"missing to store", entrycontent.CustomerTransferRow{CustomerExternalID: "x", FromStoreID: "a"}, "to_store_id"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry := mustEntry(t, tc.row)
			_, err := s.Process(context.Background(), entry)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("expected error mentioning %q, got %v", tc.want, err)
			}
		})
	}
}

func TestCustomerTransfer_HappyPath(t *testing.T) {
	transfers := &fakeTransfers{id: "tx-1"}
	s := NewCustomerTransferImport(transfers)
	entry := mustEntry(t, entrycontent.CustomerTransferRow{
		CustomerExternalID: "ext-1",
		FromStoreID:        "store-a",
		ToStoreID:          "store-b",
	})

	id, err := s.Process(context.Background(), entry)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if id != "tx-1" {
		t.Errorf("id: got %q, want %q", id, "tx-1")
	}
	if !transfers.called {
		t.Error("expected transfers.TransferCustomer to be called")
	}
}
