package services

import (
	"time"

	"github.com/apigateway-manager/database"
	"github.com/apigateway-manager/models"
)

type RateLimitService struct{}

func NewRateLimitService() *RateLimitService {
	return &RateLimitService{}
}

func (s *RateLimitService) GetAll() ([]models.RateLimit, error) {
	rows, err := database.DB.Query(
		"SELECT id, name, requests_per_second, requests_per_minute, burst_size, description, is_active, created_at, updated_at FROM rate_limits ORDER BY created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var limits []models.RateLimit
	for rows.Next() {
		var rl models.RateLimit
		var isActive int
		if err := rows.Scan(&rl.ID, &rl.Name, &rl.RequestsPerSecond, &rl.RequestsPerMinute, &rl.BurstSize, &rl.Description, &isActive, &rl.CreatedAt, &rl.UpdatedAt); err != nil {
			return nil, err
		}
		rl.IsActive = isActive == 1
		limits = append(limits, rl)
	}
	return limits, nil
}

func (s *RateLimitService) Create(rl *models.RateLimit) error {
	result, err := database.DB.Exec(
		"INSERT INTO rate_limits (name, requests_per_second, requests_per_minute, burst_size, description, is_active, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		rl.Name, rl.RequestsPerSecond, rl.RequestsPerMinute, rl.BurstSize, rl.Description, 1, time.Now(), time.Now(),
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	rl.ID = id
	return nil
}

func (s *RateLimitService) Delete(id int64) error {
	_, err := database.DB.Exec("DELETE FROM rate_limits WHERE id = ?", id)
	return err
}

func (s *RateLimitService) ToggleStatus(id int64) error {
	_, err := database.DB.Exec(
		"UPDATE rate_limits SET is_active = CASE WHEN is_active = 1 THEN 0 ELSE 1 END, updated_at = ? WHERE id = ?",
		time.Now(), id,
	)
	return err
}

func (s *RateLimitService) GetAllActive() ([]models.RateLimit, error) {
	rows, err := database.DB.Query(
		"SELECT id, name FROM rate_limits WHERE is_active = 1 ORDER BY name ASC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var limits []models.RateLimit
	for rows.Next() {
		var rl models.RateLimit
		if err := rows.Scan(&rl.ID, &rl.Name); err != nil {
			return nil, err
		}
		limits = append(limits, rl)
	}
	return limits, nil
}