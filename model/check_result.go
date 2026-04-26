package model

import "time"

type CheckResult struct {
	ID             int       `json:"id"`
	TargetID       int       `json:"target_id"`
	Status         string    `json:"status"`
	ResponseTimeMs int64     `json:"response_time_ms"`
	CheckedAt      time.Time `json:"checked_at"`
}
