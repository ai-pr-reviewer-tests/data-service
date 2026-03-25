package converter

import (
	"testing"
	"time"
)

func TestRecordToProto(t *testing.T) {
	now := time.Now()
	m := &RecordModel{
		ID:        "test-id",
		Source:    "test",
		Payload:   []byte("data"),
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}

	p := RecordToProto(m)
	if p.ID != "test-id" {
		t.Errorf("expected id test-id, got %s", p.ID)
	}
	if p.Source != "test" {
		t.Errorf("expected source test, got %s", p.Source)
	}
}

func TestRecordToProtoNil(t *testing.T) {
	p := RecordToProto(nil)
	if p != nil {
		t.Error("expected nil for nil input")
	}
}

func TestRecordFromProto(t *testing.T) {
	p := &RecordProto{
		ID:        "test-id",
		Source:    "test",
		CreatedAt: time.Now().Format(time.RFC3339),
		UpdatedAt: time.Now().Format(time.RFC3339),
	}

	m, err := RecordFromProto(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.ID != "test-id" {
		t.Errorf("expected id test-id, got %s", m.ID)
	}
}

func TestRecordsToProto(t *testing.T) {
	models := []*RecordModel{
		{ID: "1"},
		{ID: "2"},
	}
	protos := RecordsToProto(models)
	if len(protos) != 2 {
		t.Errorf("expected 2 protos, got %d", len(protos))
	}
}
