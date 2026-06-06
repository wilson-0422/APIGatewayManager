package models

import "time"

type Service struct {
	ID                  int64     `json:"id"`
	Name                string    `json:"name"`
	Description         string    `json:"description"`
	Protocol            string    `json:"protocol"`
	Host                string    `json:"host"`
	Port                int       `json:"port"`
	HealthCheckPath     string    `json:"health_check_path"`
	HealthCheckInterval int       `json:"health_check_interval"`
	Timeout             int       `json:"timeout"`
	Retries             int       `json:"retries"`
	IsActive            bool      `json:"is_active"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}