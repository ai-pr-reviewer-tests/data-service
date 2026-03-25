package converter

import (
	"testing"
)

func TestBatchRequestToProto(t *testing.T) {
	m := &BatchRequestModel{RecordIDs: []string{"id1", "id2"}}
	p := BatchRequestToProto(m)
	if len(p.RecordIDs) != 2 {
		t.Errorf("expected 2 record IDs, got %d", len(p.RecordIDs))
	}
}

func TestBatchRequestToProtoNil(t *testing.T) {
	p := BatchRequestToProto(nil)
	if p != nil {
		t.Error("expected nil for nil input")
	}
}

func TestBatchRequestFromProto(t *testing.T) {
	p := &BatchRequestProto{RecordIDs: []string{"id1"}}
	m := BatchRequestFromProto(p)
	if len(m.RecordIDs) != 1 {
		t.Errorf("expected 1 record ID, got %d", len(m.RecordIDs))
	}
}

func TestBatchResponseToProto(t *testing.T) {
	m := &BatchResponseModel{
		Results: []*ResultModel{
			{RecordID: "id1", Success: true},
		},
		TotalCount:   1,
		SuccessCount: 1,
		FailureCount: 0,
	}
	p := BatchResponseToProto(m)
	if p.TotalCount != 1 {
		t.Errorf("expected total_count 1, got %d", p.TotalCount)
	}
}

func TestBatchResponseFromProto(t *testing.T) {
	p := &BatchResponseProto{
		Results: []*ResultProto{
			{RecordID: "id1", Success: true},
		},
		TotalCount:   1,
		SuccessCount: 1,
	}
	m := BatchResponseFromProto(p)
	if m.TotalCount != 1 {
		t.Errorf("expected total_count 1, got %d", m.TotalCount)
	}
}

func TestBatchResponseToJSON(t *testing.T) {
	m := &BatchResponseModel{
		Results: []*ResultModel{
			{RecordID: "id1", Success: true, Message: "ok", Duration: 100},
		},
		TotalCount:   1,
		SuccessCount: 1,
	}
	j := BatchResponseToJSON(m)
	if j["total_count"] != 1 {
		t.Errorf("expected total_count 1, got %v", j["total_count"])
	}
}

func TestBatchResponseToJSONNil(t *testing.T) {
	j := BatchResponseToJSON(nil)
	if j != nil {
		t.Error("expected nil for nil input")
	}
}
