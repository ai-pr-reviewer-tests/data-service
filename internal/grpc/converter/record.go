package converter

import (
	"time"
)

// RecordProto represents the protobuf record message.
type RecordProto struct {
	ID        string
	Source    string
	Payload   []byte
	Status    string
	CreatedAt string
	UpdatedAt string
}

// RecordModel represents the internal record model.
type RecordModel struct {
	ID        string
	Source    string
	Payload   []byte
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// RecordToProto converts an internal record model to a protobuf message.
func RecordToProto(m *RecordModel) *RecordProto {
	if m == nil {
		return nil
	}
	return &RecordProto{
		ID:        m.ID,
		Source:    m.Source,
		Payload:   m.Payload,
		Status:    m.Status,
		CreatedAt: m.CreatedAt.Format(time.RFC3339),
		UpdatedAt: m.UpdatedAt.Format(time.RFC3339),
	}
}

// RecordFromProto converts a protobuf message to an internal record model.
func RecordFromProto(p *RecordProto) (*RecordModel, error) {
	if p == nil {
		return nil, nil
	}

	createdAt, err := time.Parse(time.RFC3339, p.CreatedAt)
	if err != nil {
		createdAt = time.Now()
	}
	updatedAt, err := time.Parse(time.RFC3339, p.UpdatedAt)
	if err != nil {
		updatedAt = time.Now()
	}

	return &RecordModel{
		ID:        p.ID,
		Source:    p.Source,
		Payload:   p.Payload,
		Status:    p.Status,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

// RecordsToProto converts a slice of record models to protobuf messages.
func RecordsToProto(models []*RecordModel) []*RecordProto {
	protos := make([]*RecordProto, 0, len(models))
	for _, m := range models {
		protos = append(protos, RecordToProto(m))
	}
	return protos
}
