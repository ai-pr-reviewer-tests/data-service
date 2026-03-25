package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

// KeyRotator defines the interface for key rotation operations.
type KeyRotator interface {
	RotateKey(ctx context.Context, owner string) (*model.APIKey, error)
}

// KeyRotationHandler handles API key rotation requests.
type KeyRotationHandler struct {
	rotator KeyRotator
}

// NewKeyRotationHandler creates a new handler for key rotation endpoints.
func NewKeyRotationHandler(rotator KeyRotator) *KeyRotationHandler {
	return &KeyRotationHandler{rotator: rotator}
}

// RotateKey handles POST /api/v1/keys/rotate requests.
func (h *KeyRotationHandler) RotateKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Owner string `json:"owner"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.Owner == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "owner is required"})
		return
	}

	newKey, err := h.rotator.RotateKey(r.Context(), req.Owner)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"key":        newKey.Key,
		"owner":      newKey.Owner,
		"expires_at": newKey.ExpiresAt.Format("2006-01-02T15:04:05Z"),
	})
}
