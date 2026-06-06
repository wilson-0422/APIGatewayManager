package models

import "time"

type APIKey struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	KeyValue    string     `json:"key_value"`
	UserID      int64      `json:"user_id"`
	RateLimitID int64      `json:"rate_limit_id"`
	IsActive    bool       `json:"is_active"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}