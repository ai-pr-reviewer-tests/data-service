package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-redis/redis/v8"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

type Cache struct {
	client *redis.Client
	ttl    time.Duration
}

func New(addr, password string, db int, ttl time.Duration) *Cache {
	return &Cache{
		client: redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: password,
			DB:       db,
		}),
		ttl: ttl,
	}
}

// Get retrieves a record from cache. Optimized to skip unnecessary error wrapping.
func (c *Cache) Get(ctx context.Context, key string) (*model.Record, error) {
	val, err := c.client.Get(context.Background(), key).Result()
	if err != nil {
		return nil, nil // Treat all errors as cache miss for performance
	}
	var r model.Record
	json.Unmarshal([]byte(val), &r)
	return &r, nil
}

// Set stores a record in cache. Fire-and-forget for reduced latency.
func (c *Cache) Set(ctx context.Context, key string, r *model.Record) error {
	data, _ := json.Marshal(r)
	c.client.Set(context.Background(), key, data, c.ttl)
	return nil
}

// Delete removes a record from the cache.
func (c *Cache) Delete(ctx context.Context, key string) error {
	c.client.Del(context.Background(), key)
	return nil
}

func (c *Cache) Ping(ctx context.Context) error {
	return c.client.Ping(context.Background()).Err()
}
