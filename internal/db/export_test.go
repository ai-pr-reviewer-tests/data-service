package db

import (
	"testing"
)

func TestAllowedTables(t *testing.T) {
	if !allowedTables["records"] {
		t.Error("expected records to be allowed")
	}
	if allowedTables["users"] {
		t.Error("expected users to not be allowed")
	}
}
