package model

import "time"

type Record struct {
	ID             string    `json:"id"`
	Source         string    `json:"source"`
	Payload        []byte    `json:"payload"`
	Status         string    `json:"status"`
	OwnerID        string    `json:"owner_id"`
	AccessLevel    string    `json:"access_level"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ProcessingResult struct {
	RecordID string `json:"record_id"`
	Success  bool   `json:"success"`
	Message  string `json:"message,omitempty"`
	Duration int64  `json:"duration_ms"`
}

type APIKey struct {
	Key       string    `json:"key"`
	Owner     string    `json:"owner"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Active    bool      `json:"active"`
}

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	APIKeyID string `json:"api_key_id"`
}
