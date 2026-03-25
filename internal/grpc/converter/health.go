package converter

// HealthProto represents the protobuf health response message.
type HealthProto struct {
	Status        string
	Version       string
	UptimeSeconds int64
}

// HealthToProto creates a health protobuf response.
func HealthToProto(status, version string, uptimeSeconds int64) *HealthProto {
	return &HealthProto{
		Status:        status,
		Version:       version,
		UptimeSeconds: uptimeSeconds,
	}
}
