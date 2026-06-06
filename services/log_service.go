package services

import (
	"github.com/apigateway-manager/database"
	"github.com/apigateway-manager/models"
)

type LogService struct{}

func NewLogService() *LogService {
	return &LogService{}
}

func (s *LogService) GetAll(page, pageSize int) ([]models.RequestLog, int, error) {
	var total int
	err := database.DB.QueryRow("SELECT COUNT(*) FROM request_logs").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	rows, err := database.DB.Query(
		"SELECT id, COALESCE(route_id,0), COALESCE(api_key_id,0), method, path, status_code, latency_ms, client_ip, user_agent, request_body, response_body, is_error, error_message, created_at FROM request_logs ORDER BY created_at DESC LIMIT ? OFFSET ?",
		pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []models.RequestLog
	for rows.Next() {
		var l models.RequestLog
		var isError int
		if err := rows.Scan(&l.ID, &l.RouteID, &l.APIKeyID, &l.Method, &l.Path, &l.StatusCode, &l.LatencyMs, &l.ClientIP, &l.UserAgent, &l.RequestBody, &l.ResponseBody, &isError, &l.ErrorMessage, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		l.IsError = isError == 1
		logs = append(logs, l)
	}
	return logs, total, nil
}

func (s *LogService) GetByID(id int64) (*models.RequestLog, error) {
	l := &models.RequestLog{}
	var isError int
	err := database.DB.QueryRow(
		"SELECT id, COALESCE(route_id,0), COALESCE(api_key_id,0), method, path, status_code, latency_ms, client_ip, user_agent, request_body, response_body, is_error, error_message, created_at FROM request_logs WHERE id = ?",
		id,
	).Scan(&l.ID, &l.RouteID, &l.APIKeyID, &l.Method, &l.Path, &l.StatusCode, &l.LatencyMs, &l.ClientIP, &l.UserAgent, &l.RequestBody, &l.ResponseBody, &isError, &l.ErrorMessage, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	l.IsError = isError == 1
	return l, nil
}

func (s *LogService) GetStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	var totalRequests int
	database.DB.QueryRow("SELECT COUNT(*) FROM request_logs").Scan(&totalRequests)
	stats["total_requests"] = totalRequests

	var errorCount int
	database.DB.QueryRow("SELECT COUNT(*) FROM request_logs WHERE is_error = 1").Scan(&errorCount)
	stats["error_count"] = errorCount

	var avgLatency float64
	database.DB.QueryRow("SELECT COALESCE(AVG(latency_ms), 0) FROM request_logs").Scan(&avgLatency)
	stats["avg_latency_ms"] = avgLatency

	var todayRequests int
	database.DB.QueryRow("SELECT COUNT(*) FROM request_logs WHERE date(created_at) = date('now')").Scan(&todayRequests)
	stats["today_requests"] = todayRequests

	return stats, nil
}