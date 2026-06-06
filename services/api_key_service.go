package services

import (
	"time"

	"github.com/apigateway-manager/database"
	"github.com/apigateway-manager/models"
	"github.com/google/uuid"
)

type APIKeyService struct{}

func NewAPIKeyService() *APIKeyService {
	return &APIKeyService{}
}

func (s *APIKeyService) GetAll() ([]models.APIKey, error) {
	rows, err := database.DB.Query(
		"SELECT id, name, key_value, COALESCE(user_id,0), COALESCE(rate_limit_id,0), is_active, expires_at, created_at, updated_at FROM api_keys ORDER BY created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []models.APIKey
	for rows.Next() {
		var key models.APIKey
		var isActive int
		var expiresAt sqlNullTime
		if err := rows.Scan(&key.ID, &key.Name, &key.KeyValue, &key.UserID, &key.RateLimitID, &isActive, &expiresAt, &key.CreatedAt, &key.UpdatedAt); err != nil {
			return nil, err
		}
		key.IsActive = isActive == 1
		if expiresAt.Valid {
			key.ExpiresAt = &expiresAt.Time
		}
		keys = append(keys, key)
	}
	return keys, nil
}

type sqlNullTime struct {
	time.Time
	Valid bool
}

func (nt *sqlNullTime) Scan(value interface{}) error {
	if value == nil {
		nt.Valid = false
		return nil
	}
	nt.Valid = true
	switch v := value.(type) {
	case time.Time:
		nt.Time = v
	case string:
		t, err := time.Parse("2006-01-02 15:04:05", v)
		if err != nil {
			t, err = time.Parse(time.RFC3339, v)
			if err != nil {
				return err
			}
		}
		nt.Time = t
	}
	return nil
}

func (s *APIKeyService) Create(key *models.APIKey) error {
	key.KeyValue = "ak-" + uuid.New().String()
	var expiresAt interface{}
	if key.ExpiresAt != nil {
		expiresAt = key.ExpiresAt.Format("2006-01-02 15:04:05")
	}
	result, err := database.DB.Exec(
		"INSERT INTO api_keys (name, key_value, user_id, rate_limit_id, is_active, expires_at, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		key.Name, key.KeyValue, key.UserID, key.RateLimitID, 1, expiresAt, time.Now(), time.Now(),
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	key.ID = id
	return nil
}

func (s *APIKeyService) Delete(id int64) error {
	_, err := database.DB.Exec("DELETE FROM api_keys WHERE id = ?", id)
	return err
}

func (s *APIKeyService) ToggleStatus(id int64) error {
	_, err := database.DB.Exec(
		"UPDATE api_keys SET is_active = CASE WHEN is_active = 1 THEN 0 ELSE 1 END, updated_at = ? WHERE id = ?",
		time.Now(), id,
	)
	return err
}