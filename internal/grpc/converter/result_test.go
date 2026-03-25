package converter

import (
	"testing"
)

func TestResultToProto(t *testing.T) {
	m := &ResultModel{
		RecordID: "test-id",
		Success:  true,
		Message:  "ok",
		Duration: 100,
	}

	p := ResultToProto(m)
	if p.RecordID != "test-id" {
		t.Errorf("expected record_id test-id, got %s", p.RecordID)
	}
	if !p.Success {
		t.Error("expected success true")
	}
}

func TestResultToProtoNil(t *testing.T) {
	p := ResultToProto(nil)
	if p != nil {
		t.Error("expected nil for nil input")
	}
}

func TestResultFromProto(t *testing.T) {
	p := &ResultProto{
		RecordID:   "test-id",
		Success:    true,
		DurationMs: 100,
	}

	m := ResultFromProto(p)
	if m.RecordID != "test-id" {
		t.Errorf("expected record_id test-id, got %s", m.RecordID)
	}
}
