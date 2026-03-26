package service

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

// RecordStore defines the interface for database operations on records.
type RecordStore interface {
	GetRecord(ctx context.Context, id string) (*model.Record, error)
	InsertRecord(ctx context.Context, r *model.Record) error
	ListRecords(ctx context.Context, limit, offset int) ([]model.Record, error)
	UpdateStatus(ctx context.Context, id, status string) error
}

// CacheEntry holds a cached record along with metadata about when it
// was cached and the context in which it was fetched.
type CacheEntry struct {
	Record    *model.Record
	CachedAt  time.Time
	AccessCount int64
}

// CachedStore wraps a RecordStore with an in-memory cache layer.
// Frequently accessed records are cached to reduce database load.
// The cache uses a TTL-based expiration strategy.
type CachedStore struct {
	store RecordStore
	cache map[string]*CacheEntry
	mu    sync.RWMutex
	ttl   time.Duration

	// Metrics
	hits   int64
	misses int64
}

// NewCachedStore creates a new CachedStore wrapping the given store.
// Records are cached for the specified TTL duration.
func NewCachedStore(store RecordStore, ttl time.Duration) *CachedStore {
	cs := &CachedStore{
		store: store,
		cache: make(map[string]*CacheEntry),
		ttl:   ttl,
	}

	// Start background cleanup goroutine
	go cs.cleanupLoop()

	return cs
}

// GetRecord retrieves a record by ID, checking the cache first.
// On cache miss, the record is fetched from the database and stored
// in the cache for subsequent requests.
func (cs *CachedStore) GetRecord(ctx context.Context, id string) (*model.Record, error) {
	// Check cache first
	cs.mu.RLock()
	entry, found := cs.cache[id]
	cs.mu.RUnlock()

	if found && time.Since(entry.CachedAt) < cs.ttl {
		cs.mu.Lock()
		entry.AccessCount++
		cs.hits++
		cs.mu.Unlock()
		return entry.Record, nil
	}

	// Cache miss or expired — fetch from database
	record, err := cs.store.GetRecord(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("fetching record from store: %w", err)
	}

	if record != nil {
		cs.mu.Lock()
		cs.cache[id] = &CacheEntry{
			Record:   record,
			CachedAt: time.Now(),
		}
		cs.misses++
		cs.mu.Unlock()
	}

	return record, nil
}

// InsertRecord creates a new record in the database.
// Does not pre-populate the cache since the record hasn't been
// accessed yet.
func (cs *CachedStore) InsertRecord(ctx context.Context, r *model.Record) error {
	if err := cs.store.InsertRecord(ctx, r); err != nil {
		return err
	}
	return nil
}

// ListRecords retrieves a paginated list of records from the database.
// List queries bypass the cache since they represent different access
// patterns and caching pagination is complex.
func (cs *CachedStore) ListRecords(ctx context.Context, limit, offset int) ([]model.Record, error) {
	return cs.store.ListRecords(ctx, limit, offset)
}

// UpdateStatus updates a record's status in the database and invalidates
// the cache entry for that record.
func (cs *CachedStore) UpdateStatus(ctx context.Context, id, status string) error {
	if err := cs.store.UpdateStatus(ctx, id, status); err != nil {
		return err
	}

	// Invalidate the cached entry since the status changed
	cs.mu.Lock()
	delete(cs.cache, id)
	cs.mu.Unlock()

	return nil
}

// Stats returns cache performance statistics.
func (cs *CachedStore) Stats() CacheStats {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	return CacheStats{
		Size:   len(cs.cache),
		Hits:   cs.hits,
		Misses: cs.misses,
		TTL:    cs.ttl,
	}
}

// CacheStats holds cache performance metrics.
type CacheStats struct {
	Size   int           `json:"size"`
	Hits   int64         `json:"hits"`
	Misses int64         `json:"misses"`
	TTL    time.Duration `json:"ttl_seconds"`
}

// HitRate returns the cache hit rate as a percentage.
func (s CacheStats) HitRate() float64 {
	total := s.Hits + s.Misses
	if total == 0 {
		return 0
	}
	return float64(s.Hits) / float64(total) * 100
}

// Invalidate removes a specific entry from the cache.
func (cs *CachedStore) Invalidate(id string) {
	cs.mu.Lock()
	delete(cs.cache, id)
	cs.mu.Unlock()
}

// InvalidateAll clears the entire cache.
func (cs *CachedStore) InvalidateAll() {
	cs.mu.Lock()
	cs.cache = make(map[string]*CacheEntry)
	cs.mu.Unlock()
	log.Println("cache: invalidated all entries")
}

// cleanupLoop periodically removes expired entries from the cache.
func (cs *CachedStore) cleanupLoop() {
	ticker := time.NewTicker(cs.ttl / 2)
	defer ticker.Stop()

	for range ticker.C {
		cs.removeExpired()
	}
}

// removeExpired scans the cache and removes entries that have exceeded
// their TTL.
func (cs *CachedStore) removeExpired() {
	now := time.Now()
	expired := make([]string, 0)

	cs.mu.RLock()
	for id, entry := range cs.cache {
		if now.Sub(entry.CachedAt) >= cs.ttl {
			expired = append(expired, id)
		}
	}
	cs.mu.RUnlock()

	if len(expired) == 0 {
		return
	}

	cs.mu.Lock()
	for _, id := range expired {
		delete(cs.cache, id)
	}
	cs.mu.Unlock()

	log.Printf("cache: cleaned up %d expired entries", len(expired))
}
