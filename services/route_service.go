package services

import (
	"time"

	"github.com/apigateway-manager/database"
	"github.com/apigateway-manager/models"
)

type RouteService struct{}

func NewRouteService() *RouteService {
	return &RouteService{}
}

func (s *RouteService) GetAll() ([]models.Route, error) {
	rows, err := database.DB.Query(
		`SELECT r.id, r.name, r.path, r.method, r.service_id, COALESCE(s.name, ''), r.strip_path, r.preserve_host, r.priority, r.is_active, r.description, r.created_at, r.updated_at 
		 FROM routes r LEFT JOIN upstream_services s ON r.service_id = s.id ORDER BY r.priority DESC, r.created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var routes []models.Route
	for rows.Next() {
		var route models.Route
		var isActive, stripPath, preserveHost int
		if err := rows.Scan(&route.ID, &route.Name, &route.Path, &route.Method, &route.ServiceID, &route.ServiceName, &stripPath, &preserveHost, &route.Priority, &isActive, &route.Description, &route.CreatedAt, &route.UpdatedAt); err != nil {
			return nil, err
		}
		route.IsActive = isActive == 1
		route.StripPath = stripPath == 1
		route.PreserveHost = preserveHost == 1
		routes = append(routes, route)
	}
	return routes, nil
}

func (s *RouteService) GetByID(id int64) (*models.Route, error) {
	route := &models.Route{}
	var isActive, stripPath, preserveHost int
	err := database.DB.QueryRow(
		`SELECT r.id, r.name, r.path, r.method, r.service_id, COALESCE(s.name, ''), r.strip_path, r.preserve_host, r.priority, r.is_active, r.description, r.created_at, r.updated_at 
		 FROM routes r LEFT JOIN upstream_services s ON r.service_id = s.id WHERE r.id = ?`,
		id,
	).Scan(&route.ID, &route.Name, &route.Path, &route.Method, &route.ServiceID, &route.ServiceName, &stripPath, &preserveHost, &route.Priority, &isActive, &route.Description, &route.CreatedAt, &route.UpdatedAt)
	if err != nil {
		return nil, err
	}
	route.IsActive = isActive == 1
	route.StripPath = stripPath == 1
	route.PreserveHost = preserveHost == 1
	return route, nil
}

func (s *RouteService) Create(route *models.Route) error {
	stripPath := 0
	if route.StripPath {
		stripPath = 1
	}
	preserveHost := 0
	if route.PreserveHost {
		preserveHost = 1
	}
	result, err := database.DB.Exec(
		"INSERT INTO routes (name, path, method, service_id, strip_path, preserve_host, priority, is_active, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		route.Name, route.Path, route.Method, route.ServiceID, stripPath, preserveHost, route.Priority, 1, route.Description, time.Now(), time.Now(),
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	route.ID = id
	return nil
}

func (s *RouteService) Update(route *models.Route) error {
	isActive := 0
	if route.IsActive {
		isActive = 1
	}
	stripPath := 0
	if route.StripPath {
		stripPath = 1
	}
	preserveHost := 0
	if route.PreserveHost {
		preserveHost = 1
	}
	_, err := database.DB.Exec(
		"UPDATE routes SET name=?, path=?, method=?, service_id=?, strip_path=?, preserve_host=?, priority=?, is_active=?, description=?, updated_at=? WHERE id=?",
		route.Name, route.Path, route.Method, route.ServiceID, stripPath, preserveHost, route.Priority, isActive, route.Description, time.Now(), route.ID,
	)
	return err
}

func (s *RouteService) Delete(id int64) error {
	_, err := database.DB.Exec("DELETE FROM routes WHERE id = ?", id)
	return err
}

func (s *RouteService) ToggleStatus(id int64) error {
	_, err := database.DB.Exec(
		"UPDATE routes SET is_active = CASE WHEN is_active = 1 THEN 0 ELSE 1 END, updated_at = ? WHERE id = ?",
		time.Now(), id,
	)
	return err
}