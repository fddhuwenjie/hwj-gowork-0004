package model

import "time"

type BottleStatus string

const (
	StatusAvailable  BottleStatus = "available"
	StatusAssigned   BottleStatus = "assigned"
	StatusSampled    BottleStatus = "sampled"
	StatusHandedOver BottleStatus = "handed_over"
)

type Batch struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	BottleIDs []string  `json:"bottle_ids"`
}

type SampleInfo struct {
	River     string    `json:"river"`
	Sampler   string    `json:"sampler"`
	SampledAt time.Time `json:"sampled_at"`
}

type HandoverInfo struct {
	HandedOverBy string    `json:"handed_over_by"`
	ReceivedBy   string    `json:"received_by"`
	HandedOverAt time.Time `json:"handed_over_at"`
}

type Bottle struct {
	ID           string         `json:"id"`
	BatchID      string         `json:"batch_id"`
	Status       BottleStatus   `json:"status"`
	AssignedTo   string         `json:"assigned_to,omitempty"`
	AssignedAt   time.Time      `json:"assigned_at,omitempty"`
	SampleInfo   *SampleInfo    `json:"sample_info,omitempty"`
	HandoverInfo *HandoverInfo  `json:"handover_info,omitempty"`
}
