package services

import (
	"time"

	"github.com/apigateway-manager/database"
	"github.com/apigateway-manager/models"
)

type ServiceService struct{}

func NewServiceService() *ServiceService {
	return &ServiceService{}
}

func (s *ServiceService) GetAll() ([]models.Service, error) {
	rows, err := database.DB.Query(
		"SELECT id, name, description, protocol, host, port, health_check_path, health_check_interval, timeout, retries, is_active, created_at, updated_at FROM upstream_services ORDER BY created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []models.Service
	for rows.Next() {
		var svc models.Service
		var isActive int
		if err := rows.Scan(&svc.ID, &svc.Name, &svc.Description, &svc.Protocol, &svc.Host, &svc.Port, &svc.HealthCheckPath, &svc.HealthCheckInterval, &svc.Timeout, &svc.Retries, &isActive, &svc.CreatedAt, &svc.UpdatedAt); err != nil {
			return nil, err
		}
		svc.IsActive = isActive == 1
		services = append(services, svc)
	}
	return services, nil
}

func (s *ServiceService) GetByID(id int64) (*models.Service, error) {
	svc := &models.Service{}
	var isActive int
	err := database.DB.QueryRow(
		"SELECT id, name, description, protocol, host, port, health_check_path, health_check_interval, timeout, retries, is_active, created_at, updated_at FROM upstream_services WHERE id = ?",
		id,
	).Scan(&svc.ID, &svc.Name, &svc.Description, &svc.Protocol, &svc.Host, &svc.Port, &svc.HealthCheckPath, &svc.HealthCheckInterval, &svc.Timeout, &svc.Retries, &isActive, &svc.CreatedAt, &svc.UpdatedAt)
	if err != nil {
		return nil, err
	}
	svc.IsActive = isActive == 1
	return svc, nil
}

func (s *ServiceService) Create(svc *models.Service) error {
	result, err := database.DB.Exec(
		"INSERT INTO upstream_services (name, description, protocol, host, port, health_check_path, health_check_interval, timeout, retries, is_active, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		svc.Name, svc.Description, svc.Protocol, svc.Host, svc.Port, svc.HealthCheckPath, svc.HealthCheckInterval, svc.Timeout, svc.Retries, 1, time.Now(), time.Now(),
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	svc.ID = id
	return nil
}

func (s *ServiceService) Update(svc *models.Service) error {
	isActive := 0
	if svc.IsActive {
		isActive = 1
	}
	_, err := database.DB.Exec(
		"UPDATE upstream_services SET name=?, description=?, protocol=?, host=?, port=?, health_check_path=?, health_check_interval=?, timeout=?, retries=?, is_active=?, updated_at=? WHERE id=?",
		svc.Name, svc.Description, svc.Protocol, svc.Host, svc.Port, svc.HealthCheckPath, svc.HealthCheckInterval, svc.Timeout, svc.Retries, isActive, time.Now(), svc.ID,
	)
	return err
}

func (s *ServiceService) Delete(id int64) error {
	_, err := database.DB.Exec("DELETE FROM upstream_services WHERE id = ?", id)
	return err
}

func (s *ServiceService) ToggleStatus(id int64) error {
	_, err := database.DB.Exec(
		"UPDATE upstream_services SET is_active = CASE WHEN is_active = 1 THEN 0 ELSE 1 END, updated_at = ? WHERE id = ?",
		time.Now(), id,
	)
	return err
}

func (s *ServiceService) GetAllActive() ([]models.Service, error) {
	rows, err := database.DB.Query(
		"SELECT id, name FROM upstream_services WHERE is_active = 1 ORDER BY name ASC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []models.Service
	for rows.Next() {
		var svc models.Service
		if err := rows.Scan(&svc.ID, &svc.Name); err != nil {
			return nil, err
		}
		services = append(services, svc)
	}
	return services, nil
}