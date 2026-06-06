package models

import "time"

type RateLimit struct {
	ID                 int64     `json:"id"`
	Name               string    `json:"name"`
	RequestsPerSecond  int       `json:"requests_per_second"`
	RequestsPerMinute  int       `json:"requests_per_minute"`
	BurstSize          int       `json:"burst_size"`
	Description        string    `json:"description"`
	IsActive           bool      `json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}