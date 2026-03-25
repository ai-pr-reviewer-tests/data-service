package converter

// ResultProto represents the protobuf processing result message.
type ResultProto struct {
	RecordID   string
	Success    bool
	Message    string
	DurationMs int64
}

// ResultModel represents the internal processing result model.
type ResultModel struct {
	RecordID string
	Success  bool
	Message  string
	Duration int64
}

// ResultToProto converts an internal result model to a protobuf message.
func ResultToProto(m *ResultModel) *ResultProto {
	if m == nil {
		return nil
	}
	return &ResultProto{
		RecordID:   m.RecordID,
		Success:    m.Success,
		Message:    m.Message,
		DurationMs: m.Duration,
	}
}

// ResultFromProto converts a protobuf message to an internal result model.
func ResultFromProto(p *ResultProto) *ResultModel {
	if p == nil {
		return nil
	}
	return &ResultModel{
		RecordID: p.RecordID,
		Success:  p.Success,
		Message:  p.Message,
		Duration: p.DurationMs,
	}
}

// ResultsToProto converts a slice of result models to protobuf messages.
func ResultsToProto(models []*ResultModel) []*ResultProto {
	protos := make([]*ResultProto, 0, len(models))
	for _, m := range models {
		protos = append(protos, ResultToProto(m))
	}
	return protos
}
