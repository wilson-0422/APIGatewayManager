package handlers

import (
	"net/http"

	"github.com/apigateway-manager/database"
	"github.com/apigateway-manager/services"
	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	logService     *services.LogService
	serviceService *services.ServiceService
	routeService   *services.RouteService
}

func NewDashboardHandler() *DashboardHandler {
	return &DashboardHandler{
		logService:     services.NewLogService(),
		serviceService: services.NewServiceService(),
		routeService:   services.NewRouteService(),
	}
}

func (h *DashboardHandler) Index(c *gin.Context) {
	stats, _ := h.logService.GetStats()

	services, _ := h.serviceService.GetAll()
	routes, _ := h.routeService.GetAll()

	var activeServices int
	for _, s := range services {
		if s.IsActive {
			activeServices++
		}
	}

	var activeRoutes int
	for _, r := range routes {
		if r.IsActive {
			activeRoutes++
		}
	}

	var apiKeyCount int
	database.DB.QueryRow("SELECT COUNT(*) FROM api_keys WHERE is_active = 1").Scan(&apiKeyCount)

	var pluginCount int
	database.DB.QueryRow("SELECT COUNT(*) FROM auth_plugins WHERE is_active = 1").Scan(&pluginCount)

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"title":          "仪表盘",
		"stats":          stats,
		"totalServices":  len(services),
		"activeServices": activeServices,
		"totalRoutes":    len(routes),
		"activeRoutes":   activeRoutes,
		"apiKeyCount":    apiKeyCount,
		"pluginCount":    pluginCount,
	})
}