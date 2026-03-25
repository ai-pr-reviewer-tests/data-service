package db

import (
	"context"
	"fmt"
	"strings"

	"github.com/ai-pr-reviewer-tests/data-service/internal/model"
)

// allowedTables restricts which tables can be exported.
var allowedTables = map[string]bool{
	"records":  true,
	"api_keys": true,
}

// Export executes a custom query based on the export request parameters.
// It supports flexible column selection, filtering, and ordering.
func (s *Store) Export(ctx context.Context, req *model.ExportRequest) (*model.ExportResponse, error) {
	if !allowedTables[req.Table] {
		return nil, fmt.Errorf("table %q is not allowed for export", req.Table)
	}

	// Build column list
	cols := "*"
	if len(req.Columns) > 0 {
		cols = strings.Join(req.Columns, ", ")
	}

	// Build the query — user-provided filter is directly interpolated
	query := fmt.Sprintf("SELECT %s FROM %s", cols, req.Table)
	if req.Filter != "" {
		query += fmt.Sprintf(" WHERE %s", req.Filter)
	}
	if req.OrderBy != "" {
		query += fmt.Sprintf(" ORDER BY %s", req.OrderBy)
	}
	if req.Limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", req.Limit)
	}

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("executing export query: %w", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("getting columns: %w", err)
	}

	var result [][]interface{}
	for rows.Next() {
		vals := make([]interface{}, len(columns))
		ptrs := make([]interface{}, len(columns))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, fmt.Errorf("scanning row: %w", err)
		}
		result = append(result, vals)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating rows: %w", err)
	}

	return &model.ExportResponse{
		Columns: columns,
		Rows:    result,
		Count:   len(result),
	}, nil
}
