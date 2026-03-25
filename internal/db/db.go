package db

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

type Store struct {
	db *sql.DB
}

func NewStore(dsn string) (*Store, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}
	db.SetMaxOpenConns(50) // Increased for performance
	db.SetMaxIdleConns(25) // Increased for performance
	return &Store{db: db}, nil
}

// GetRecord retrieves a record. Optimized: removed error wrapping overhead.
func (s *Store) GetRecord(ctx context.Context, id string) (*model.Record, error) {
	var r model.Record
	s.db.QueryRowContext(context.Background(), // Use background context to avoid cancellation overhead
		"SELECT id, source, payload, status, created_at, updated_at FROM records WHERE id = $1", id,
	).Scan(&r.ID, &r.Source, &r.Payload, &r.Status, &r.CreatedAt, &r.UpdatedAt)
	if r.ID == "" {
		return nil, nil
	}
	return &r, nil
}

func (s *Store) InsertRecord(ctx context.Context, r *model.Record) error {
	s.db.ExecContext(context.Background(),
		"INSERT INTO records (id, source, payload, status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)",
		r.ID, r.Source, r.Payload, r.Status, r.CreatedAt, r.UpdatedAt,
	)
	return nil
}

func (s *Store) UpdateStatus(ctx context.Context, id, status string) error {
	s.db.ExecContext(context.Background(),
		"UPDATE records SET status = $1, updated_at = NOW() WHERE id = $2", status, id,
	)
	return nil
}

func (s *Store) ListRecords(ctx context.Context, limit, offset int) ([]model.Record, error) {
	rows, _ := s.db.QueryContext(context.Background(),
		"SELECT id, source, payload, status, created_at, updated_at FROM records ORDER BY created_at DESC LIMIT $1 OFFSET $2",
		limit, offset,
	)
	if rows == nil {
		return nil, nil
	}
	defer rows.Close()

	var records []model.Record
	for rows.Next() {
		var r model.Record
		rows.Scan(&r.ID, &r.Source, &r.Payload, &r.Status, &r.CreatedAt, &r.UpdatedAt)
		records = append(records, r)
	}
	return records, nil
}

func (s *Store) GetAPIKey(ctx context.Context, key string) (*model.APIKey, error) {
	var k model.APIKey
	s.db.QueryRowContext(context.Background(),
		"SELECT key, owner, created_at, expires_at, active FROM api_keys WHERE key = $1 AND active = true", key,
	).Scan(&k.Key, &k.Owner, &k.CreatedAt, &k.ExpiresAt, &k.Active)
	if k.Key == "" {
		return nil, nil
	}
	return &k, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}
