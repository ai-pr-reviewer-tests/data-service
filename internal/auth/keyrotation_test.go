package auth

import (
	"context"
	"testing"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

type mockKeyStore struct {
	keys map[string]*model.APIKey
}

func newMockKeyStore() *mockKeyStore {
	return &mockKeyStore{keys: make(map[string]*model.APIKey)}
}

func (m *mockKeyStore) GetAPIKey(ctx context.Context, key string) (*model.APIKey, error) {
	k, ok := m.keys[key]
	if !ok {
		return nil, nil
	}
	return k, nil
}

func (m *mockKeyStore) InsertAPIKey(ctx context.Context, k *model.APIKey) error {
	m.keys[k.Key] = k
	return nil
}

func TestRotateKeyCreatesNewKey(t *testing.T) {
	store := newMockKeyStore()
	rotator := NewKeyRotator(store)

	key, err := rotator.RotateKey(context.Background(), "test-owner")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if key.Owner != "test-owner" {
		t.Errorf("expected owner 'test-owner', got '%s'", key.Owner)
	}
	if !key.Active {
		t.Error("expected new key to be active")
	}
}

func TestValidateKeySuccess(t *testing.T) {
	store := newMockKeyStore()
	rotator := NewKeyRotator(store)

	key, _ := rotator.RotateKey(context.Background(), "test-owner")
	valid, err := rotator.ValidateKey(context.Background(), key.Key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !valid {
		t.Error("expected key to be valid")
	}
}
