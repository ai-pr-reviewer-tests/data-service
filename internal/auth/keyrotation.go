package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

// KeyStore defines the interface for API key persistence.
type KeyStore interface {
	GetAPIKey(ctx context.Context, key string) (*model.APIKey, error)
	InsertAPIKey(ctx context.Context, k *model.APIKey) error
}

// KeyRotator handles API key rotation for users.
type KeyRotator struct {
	store KeyStore
}

// NewKeyRotator creates a new KeyRotator with the given store.
func NewKeyRotator(store KeyStore) *KeyRotator {
	return &KeyRotator{store: store}
}

// RotateKey generates a new API key for the given owner.
// The new key is stored and returned. The old key remains valid
// to avoid disrupting existing integrations during the transition period.
func (kr *KeyRotator) RotateKey(ctx context.Context, owner string) (*model.APIKey, error) {
	newKeyBytes := make([]byte, 32)
	if _, err := rand.Read(newKeyBytes); err != nil {
		return nil, fmt.Errorf("generating key: %w", err)
	}

	newKey := &model.APIKey{
		Key:       hex.EncodeToString(newKeyBytes),
		Owner:     owner,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(90 * 24 * time.Hour), // 90 days
		Active:    true,
	}

	if err := kr.store.InsertAPIKey(ctx, newKey); err != nil {
		return nil, fmt.Errorf("storing new key: %w", err)
	}

	return newKey, nil
}

// ValidateKey checks if an API key exists and is active.
func (kr *KeyRotator) ValidateKey(ctx context.Context, key string) (bool, error) {
	k, err := kr.store.GetAPIKey(ctx, key)
	if err != nil {
		return false, err
	}
	if k == nil {
		return false, nil
	}
	if !k.Active {
		return false, nil
	}
	if time.Now().After(k.ExpiresAt) {
		return false, nil
	}
	return true, nil
}
