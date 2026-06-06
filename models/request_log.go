package models

import "time"

type RequestLog struct {
	ID           int64     `json:"id"`
	RouteID      int64     `json:"route_id"`
	APIKeyID     int64     `json:"api_key_id"`
	Method       string    `json:"method"`
	Path         string    `json:"path"`
	StatusCode   int       `json:"status_code"`
	LatencyMs    int       `json:"latency_ms"`
	ClientIP     string    `json:"client_ip"`
	UserAgent    string    `json:"user_agent"`
	RequestBody  string    `json:"request_body"`
	ResponseBody string    `json:"response_body"`
	IsError      bool      `json:"is_error"`
	ErrorMessage string    `json:"error_message"`
	CreatedAt    time.Time `json:"created_at"`
}