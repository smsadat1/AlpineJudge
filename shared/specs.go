package shared

import (
	"github.com/google/uuid"
)

// runner's job spec
type JobSpec struct {
	Language             string `json:"language"`
	Source               string `json:"source"`
	SubmissionID         string `json:"submission_id"`
	Bucket               string `json:"bucket"`
	Testset              string `json:"testset_id"`
	PerTestMemoryLimitMB uint64 `json:"memory_limit_mb"`
	PerTestTimeoutsec    uint32 `json:"timeout_sec"`
	PerTestLogLimitKB    uint32 `json:"log_limit_kb"`
}

// testmaker's job spec
type TestsetJobSpec struct {
	JobID       uuid.UUID `json:"job_id"`
	Bucket      string    `json:"bucket"`
	TestsetID   uint32    `json:"testset_id"`
	OP          string    `json:"op"`
	RefSource   string    `json:"reference_source,omitempty"`
	GenSource   string    `json:"generator_source,omitempty"`
	ChkSource   string    `json:"checker_source,omitempty"`
	Constraints string    `json:"constraints,omitempty"`
}

// testmaker's result spec
type TestsetResultSpec struct {
	JobID     uuid.UUID `json:"job_id"`
	Status    string    `json:"status"`
	Bucket    string    `json:"bucket"`
	TestsetID uint32    `json:"testset_id"`
	Error     string    `json:"error"`
}
