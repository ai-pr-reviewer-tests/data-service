package converter

// BatchRequestProto represents the protobuf batch request message.
type BatchRequestProto struct {
	RecordIDs []string
}

// BatchResponseProto represents the protobuf batch response message.
type BatchResponseProto struct {
	Results      []*ResultProto
	TotalCount   int32
	SuccessCount int32
	FailureCount int32
}

// BatchRequestModel represents the internal batch request model.
type BatchRequestModel struct {
	RecordIDs []string
}

// BatchResponseModel represents the internal batch response model.
type BatchResponseModel struct {
	Results      []*ResultModel
	TotalCount   int
	SuccessCount int
	FailureCount int
}

// BatchRequestToProto converts an internal batch request to a protobuf message.
func BatchRequestToProto(m *BatchRequestModel) *BatchRequestProto {
	if m == nil {
		return nil
	}
	return &BatchRequestProto{
		RecordIDs: m.RecordIDs,
	}
}

// BatchRequestFromProto converts a protobuf batch request to an internal model.
func BatchRequestFromProto(p *BatchRequestProto) *BatchRequestModel {
	if p == nil {
		return nil
	}
	return &BatchRequestModel{
		RecordIDs: p.RecordIDs,
	}
}

// BatchResponseToProto converts an internal batch response to a protobuf message.
func BatchResponseToProto(m *BatchResponseModel) *BatchResponseProto {
	if m == nil {
		return nil
	}
	return &BatchResponseProto{
		Results:      ResultsToProto(m.Results),
		TotalCount:   int32(m.TotalCount),
		SuccessCount: int32(m.SuccessCount),
		FailureCount: int32(m.FailureCount),
	}
}

// BatchResponseFromProto converts a protobuf batch response to an internal model.
func BatchResponseFromProto(p *BatchResponseProto) *BatchResponseModel {
	if p == nil {
		return nil
	}
	results := make([]*ResultModel, 0, len(p.Results))
	for _, r := range p.Results {
		results = append(results, ResultFromProto(r))
	}
	return &BatchResponseModel{
		Results:      results,
		TotalCount:   int(p.TotalCount),
		SuccessCount: int(p.SuccessCount),
		FailureCount: int(p.FailureCount),
	}
}

// BatchResponseToJSON converts a batch response model to a JSON-friendly map.
func BatchResponseToJSON(m *BatchResponseModel) map[string]interface{} {
	if m == nil {
		return nil
	}
	results := make([]map[string]interface{}, 0, len(m.Results))
	for _, r := range m.Results {
		results = append(results, map[string]interface{}{
			"record_id":   r.RecordID,
			"success":     r.Success,
			"message":     r.Message,
			"duration_ms": r.Duration,
		})
	}
	return map[string]interface{}{
		"results":       results,
		"total_count":   m.TotalCount,
		"success_count": m.SuccessCount,
		"failure_count": m.FailureCount,
	}
}
