package services

import (
	"time"

	"github.com/apigateway-manager/database"
	"github.com/apigateway-manager/models"
)

type PluginService struct{}

func NewPluginService() *PluginService {
	return &PluginService{}
}

func (s *PluginService) GetAll() ([]models.AuthPlugin, error) {
	rows, err := database.DB.Query(
		"SELECT id, name, plugin_type, config_json, description, is_active, created_at, updated_at FROM auth_plugins ORDER BY created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plugins []models.AuthPlugin
	for rows.Next() {
		var p models.AuthPlugin
		var isActive int
		if err := rows.Scan(&p.ID, &p.Name, &p.PluginType, &p.ConfigJSON, &p.Description, &isActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.IsActive = isActive == 1
		plugins = append(plugins, p)
	}
	return plugins, nil
}

func (s *PluginService) Create(p *models.AuthPlugin) error {
	result, err := database.DB.Exec(
		"INSERT INTO auth_plugins (name, plugin_type, config_json, description, is_active, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		p.Name, p.PluginType, p.ConfigJSON, p.Description, 1, time.Now(), time.Now(),
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	p.ID = id
	return nil
}

func (s *PluginService) Delete(id int64) error {
	_, err := database.DB.Exec("DELETE FROM auth_plugins WHERE id = ?", id)
	return err
}

func (s *PluginService) ToggleStatus(id int64) error {
	_, err := database.DB.Exec(
		"UPDATE auth_plugins SET is_active = CASE WHEN is_active = 1 THEN 0 ELSE 1 END, updated_at = ? WHERE id = ?",
		time.Now(), id,
	)
	return err
}