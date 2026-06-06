package models

import "time"

type Route struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Path         string    `json:"path"`
	Method       string    `json:"method"`
	ServiceID    int64     `json:"service_id"`
	ServiceName  string    `json:"service_name,omitempty"`
	StripPath    bool      `json:"strip_path"`
	PreserveHost bool      `json:"preserve_host"`
	Priority     int       `json:"priority"`
	IsActive     bool      `json:"is_active"`
	Description  string    `json:"description"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}