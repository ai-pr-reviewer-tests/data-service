package model

// ExportRequest defines the parameters for a data export.
type ExportRequest struct {
	Table      string   `json:"table"`
	Columns    []string `json:"columns"`
	Filter     string   `json:"filter"`
	OrderBy    string   `json:"order_by"`
	Limit      int      `json:"limit"`
}

// ExportResponse contains the exported data rows.
type ExportResponse struct {
	Columns []string        `json:"columns"`
	Rows    [][]interface{} `json:"rows"`
	Count   int             `json:"count"`
}
