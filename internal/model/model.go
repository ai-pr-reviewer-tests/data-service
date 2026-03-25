package model

import "time"

// Record represents a data record ingested into the processing pipeline.
type Record struct {
	ID        string    `json:"id"`
	Source    string    `json:"source"`
	Payload   []byte    `json:"payload"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ProcessingResult contains the outcome of processing a single record through the pipeline.
type ProcessingResult struct {
	RecordID string `json:"record_id"`
	Success  bool   `json:"success"`
	Message  string `json:"message,omitempty"`
	Duration int64  `json:"duration_ms"`
}

// APIKey represents an API key used for service authentication.
type APIKey struct {
	Key       string    `json:"key"`
	Owner     string    `json:"owner"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Active    bool      `json:"active"`
}

// User represents an authenticated user of the service.
type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	APIKeyID string `json:"api_key_id"`
}
