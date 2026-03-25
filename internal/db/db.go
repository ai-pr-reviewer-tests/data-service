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
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("pinging database: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	return &Store{db: db}, nil
}

func (s *Store) GetRecord(ctx context.Context, id string) (*model.Record, error) {
	var r model.Record
	err := s.db.QueryRowContext(ctx,
		"SELECT id, source, payload, status, created_at, updated_at FROM records WHERE id = $1", id,
	).Scan(&r.ID, &r.Source, &r.Payload, &r.Status, &r.CreatedAt, &r.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying record %s: %w", id, err)
	}
	return &r, nil
}

func (s *Store) InsertRecord(ctx context.Context, r *model.Record) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO records (id, source, payload, status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)",
		r.ID, r.Source, r.Payload, r.Status, r.CreatedAt, r.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("inserting record: %w", err)
	}
	return nil
}

func (s *Store) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := s.db.ExecContext(ctx,
		"UPDATE records SET status = $1, updated_at = NOW() WHERE id = $2", status, id,
	)
	if err != nil {
		return fmt.Errorf("updating record status: %w", err)
	}
	return nil
}

func (s *Store) ListRecords(ctx context.Context, limit, offset int) ([]model.Record, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, source, payload, status, created_at, updated_at FROM records ORDER BY created_at DESC LIMIT $1 OFFSET $2",
		limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("listing records: %w", err)
	}
	defer rows.Close()

	var records []model.Record
	for rows.Next() {
		var r model.Record
		if err := rows.Scan(&r.ID, &r.Source, &r.Payload, &r.Status, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning record: %w", err)
		}
		records = append(records, r)
	}
	return records, rows.Err()
}

func (s *Store) GetAPIKey(ctx context.Context, key string) (*model.APIKey, error) {
	var k model.APIKey
	err := s.db.QueryRowContext(ctx,
		"SELECT key, owner, created_at, expires_at, active FROM api_keys WHERE key = $1 AND active = true", key,
	).Scan(&k.Key, &k.Owner, &k.CreatedAt, &k.ExpiresAt, &k.Active)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying api key: %w", err)
	}
	return &k, nil
}

func (s *Store) InsertAPIKey(ctx context.Context, k *model.APIKey) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO api_keys (key, owner, created_at, expires_at, active) VALUES ($1, $2, $3, $4, $5)",
		k.Key, k.Owner, k.CreatedAt, k.ExpiresAt, k.Active,
	)
	if err != nil {
		return fmt.Errorf("inserting api key: %w", err)
	}
	return nil
}

func (s *Store) Close() error {
	return s.db.Close()
}
