package model

// BatchRequest represents a request to process multiple records at once.
type BatchRequest struct {
	RecordIDs []string `json:"record_ids"`
}

// BatchResponse contains results from processing a batch of records.
type BatchResponse struct {
	Results    []ProcessingResult `json:"results"`
	TotalCount int                `json:"total_count"`
	SuccessCount int              `json:"success_count"`
	FailureCount int              `json:"failure_count"`
}
