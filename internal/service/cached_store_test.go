package service

import (
	"context"
	"testing"
	"time"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

// mockStore implements RecordStore for testing.
type mockStore struct {
	records    map[string]*model.Record
	getCalls   int
	insertCalls int
}

func newMockStore() *mockStore {
	return &mockStore{
		records: make(map[string]*model.Record),
	}
}

func (m *mockStore) GetRecord(ctx context.Context, id string) (*model.Record, error) {
	m.getCalls++
	r, ok := m.records[id]
	if !ok {
		return nil, nil
	}
	// Return a copy to simulate real DB behavior
	copy := *r
	return &copy, nil
}

func (m *mockStore) InsertRecord(ctx context.Context, r *model.Record) error {
	m.insertCalls++
	m.records[r.ID] = r
	return nil
}

func (m *mockStore) ListRecords(ctx context.Context, limit, offset int) ([]model.Record, error) {
	records := make([]model.Record, 0)
	for _, r := range m.records {
		records = append(records, *r)
	}
	return records, nil
}

func (m *mockStore) UpdateStatus(ctx context.Context, id, status string) error {
	if r, ok := m.records[id]; ok {
		r.Status = status
	}
	return nil
}

func TestCachedStore_CacheHit(t *testing.T) {
	store := newMockStore()
	store.records["rec-1"] = &model.Record{
		ID:     "rec-1",
		Source: "test",
		Status: "active",
	}

	cs := NewCachedStore(store, 5*time.Minute)
	ctx := context.Background()

	// First call — cache miss
	r1, err := cs.GetRecord(ctx, "rec-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r1 == nil {
		t.Fatal("expected record, got nil")
	}
	if store.getCalls != 1 {
		t.Errorf("expected 1 store call, got %d", store.getCalls)
	}

	// Second call — cache hit
	r2, err := cs.GetRecord(ctx, "rec-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r2 == nil {
		t.Fatal("expected record, got nil")
	}
	if store.getCalls != 1 {
		t.Errorf("expected still 1 store call after cache hit, got %d", store.getCalls)
	}
}

func TestCachedStore_CacheMiss(t *testing.T) {
	store := newMockStore()
	cs := NewCachedStore(store, 5*time.Minute)
	ctx := context.Background()

	r, err := cs.GetRecord(ctx, "nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r != nil {
		t.Error("expected nil for nonexistent record")
	}
}

func TestCachedStore_Expiration(t *testing.T) {
	store := newMockStore()
	store.records["rec-1"] = &model.Record{
		ID:     "rec-1",
		Source: "test",
		Status: "active",
	}

	// Use a very short TTL
	cs := NewCachedStore(store, 10*time.Millisecond)
	ctx := context.Background()

	// First call — cache miss
	_, _ = cs.GetRecord(ctx, "rec-1")
	if store.getCalls != 1 {
		t.Errorf("expected 1 store call, got %d", store.getCalls)
	}

	// Wait for TTL to expire
	time.Sleep(20 * time.Millisecond)

	// Should be a cache miss again
	_, _ = cs.GetRecord(ctx, "rec-1")
	if store.getCalls != 2 {
		t.Errorf("expected 2 store calls after expiry, got %d", store.getCalls)
	}
}

func TestCachedStore_InvalidateOnUpdate(t *testing.T) {
	store := newMockStore()
	store.records["rec-1"] = &model.Record{
		ID:     "rec-1",
		Source: "test",
		Status: "active",
	}

	cs := NewCachedStore(store, 5*time.Minute)
	ctx := context.Background()

	// Populate cache
	_, _ = cs.GetRecord(ctx, "rec-1")

	// Update status (should invalidate cache)
	_ = cs.UpdateStatus(ctx, "rec-1", "completed")

	// Next get should hit the store
	_, _ = cs.GetRecord(ctx, "rec-1")
	if store.getCalls != 2 {
		t.Errorf("expected 2 store calls after invalidation, got %d", store.getCalls)
	}
}

func TestCachedStore_Stats(t *testing.T) {
	store := newMockStore()
	store.records["rec-1"] = &model.Record{ID: "rec-1", Source: "test"}

	cs := NewCachedStore(store, 5*time.Minute)
	ctx := context.Background()

	// Miss
	_, _ = cs.GetRecord(ctx, "rec-1")
	// Hit
	_, _ = cs.GetRecord(ctx, "rec-1")
	// Hit
	_, _ = cs.GetRecord(ctx, "rec-1")

	stats := cs.Stats()
	if stats.Hits != 2 {
		t.Errorf("expected 2 hits, got %d", stats.Hits)
	}
	if stats.Misses != 1 {
		t.Errorf("expected 1 miss, got %d", stats.Misses)
	}
	if stats.Size != 1 {
		t.Errorf("expected cache size 1, got %d", stats.Size)
	}
}

func TestCacheStats_HitRate(t *testing.T) {
	stats := CacheStats{Hits: 80, Misses: 20}
	rate := stats.HitRate()
	if rate != 80.0 {
		t.Errorf("expected 80%% hit rate, got %.1f%%", rate)
	}
}

func TestCacheStats_HitRateZero(t *testing.T) {
	stats := CacheStats{Hits: 0, Misses: 0}
	rate := stats.HitRate()
	if rate != 0 {
		t.Errorf("expected 0%% hit rate, got %.1f%%", rate)
	}
}

func TestCachedStore_InvalidateAll(t *testing.T) {
	store := newMockStore()
	store.records["rec-1"] = &model.Record{ID: "rec-1", Source: "test"}
	store.records["rec-2"] = &model.Record{ID: "rec-2", Source: "test"}

	cs := NewCachedStore(store, 5*time.Minute)
	ctx := context.Background()

	// Populate cache
	_, _ = cs.GetRecord(ctx, "rec-1")
	_, _ = cs.GetRecord(ctx, "rec-2")

	stats := cs.Stats()
	if stats.Size != 2 {
		t.Errorf("expected cache size 2, got %d", stats.Size)
	}

	cs.InvalidateAll()

	stats = cs.Stats()
	if stats.Size != 0 {
		t.Errorf("expected empty cache after invalidateAll, got %d", stats.Size)
	}
}
