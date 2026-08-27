package domain

import "time"

type Summary struct {
	Specimen            Specimen           `json:"specimen"`
	Plan                *Plan              `json:"plan,omitempty"`
	ObservationCount    int                `json:"observation_count"`
	ReviewCount         int                `json:"review_count"`
	CoveredStages       []ObservationStage `json:"covered_stages"`
	LatestObservationAt *time.Time         `json:"latest_observation_at,omitempty"`
	LatestReview        *Review            `json:"latest_review,omitempty"`
}

type Dashboard struct {
	Specimens      int `json:"specimens"`
	Preparing      int `json:"preparing"`
	AwaitingReview int `json:"awaiting_review"`
	Preserved      int `json:"preserved"`
	Events         int `json:"events"`
}
