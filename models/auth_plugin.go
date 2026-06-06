package models

import "time"

type AuthPlugin struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	PluginType  string    `json:"plugin_type"`
	ConfigJSON  string    `json:"config_json"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}