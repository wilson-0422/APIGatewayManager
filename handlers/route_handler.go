package handlers

import (
	"net/http"
	"strconv"

	"github.com/apigateway-manager/models"
	"github.com/apigateway-manager/services"
	"github.com/gin-gonic/gin"
)

type RouteHandler struct {
	routeService   *services.RouteService
	serviceService *services.ServiceService
}

func NewRouteHandler() *RouteHandler {
	return &RouteHandler{
		routeService:   services.NewRouteService(),
		serviceService: services.NewServiceService(),
	}
}

func (h *RouteHandler) List(c *gin.Context) {
	routes, err := h.routeService.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error", gin.H{"error": "获取路由列表失败: " + err.Error()})
		return
	}
	c.HTML(http.StatusOK, "routes/list.html", gin.H{
		"title":  "路由管理",
		"routes": routes,
	})
}

func (h *RouteHandler) CreatePage(c *gin.Context) {
	servicesList, _ := h.serviceService.GetAllActive()
	c.HTML(http.StatusOK, "routes/create.html", gin.H{
		"title":    "创建路由",
		"services": servicesList,
	})
}

func (h *RouteHandler) Create(c *gin.Context) {
	route := &models.Route{
		Name:        c.PostForm("name"),
		Path:        c.PostForm("path"),
		Method:      c.PostForm("method"),
		Description: c.PostForm("description"),
	}
	serviceID, _ := strconv.ParseInt(c.PostForm("service_id"), 10, 64)
	route.ServiceID = serviceID
	priority, _ := strconv.Atoi(c.PostForm("priority"))
	route.Priority = priority
	route.StripPath = c.PostForm("strip_path") == "1"
	route.PreserveHost = c.PostForm("preserve_host") == "1"

	if route.Name == "" || route.Path == "" || route.ServiceID == 0 {
		servicesList, _ := h.serviceService.GetAllActive()
		c.HTML(http.StatusBadRequest, "routes/create.html", gin.H{
			"title":    "创建路由",
			"error":    "名称、路径和上游服务不能为空",
			"route":    route,
			"services": servicesList,
		})
		return
	}

	if route.Method == "" {
		route.Method = "GET"
	}

	if err := h.routeService.Create(route); err != nil {
		servicesList, _ := h.serviceService.GetAllActive()
		c.HTML(http.StatusInternalServerError, "routes/create.html", gin.H{
			"title":    "创建路由",
			"error":    "创建失败: " + err.Error(),
			"route":    route,
			"services": servicesList,
		})
		return
	}

	c.Redirect(http.StatusFound, "/routes")
}

func (h *RouteHandler) Detail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error", gin.H{"error": "无效的路由ID"})
		return
	}

	route, err := h.routeService.GetByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error", gin.H{"error": "路由不存在"})
		return
	}

	c.HTML(http.StatusOK, "routes/edit.html", gin.H{
		"title":    route.Name + " - 路由详情",
		"route":    route,
		"services": nil,
		"isDetail": true,
	})
}

func (h *RouteHandler) EditPage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error", gin.H{"error": "无效的路由ID"})
		return
	}

	route, err := h.routeService.GetByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error", gin.H{"error": "路由不存在"})
		return
	}

	servicesList, _ := h.serviceService.GetAllActive()

	c.HTML(http.StatusOK, "routes/create.html", gin.H{
		"title":    "编辑路由 - " + route.Name,
		"route":    route,
		"services": servicesList,
		"isEdit":   true,
	})
}

func (h *RouteHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error", gin.H{"error": "无效的路由ID"})
		return
	}

	route, err := h.routeService.GetByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error", gin.H{"error": "路由不存在"})
		return
	}

	route.Name = c.PostForm("name")
	route.Path = c.PostForm("path")
	route.Method = c.PostForm("method")
	route.Description = c.PostForm("description")
	serviceID, _ := strconv.ParseInt(c.PostForm("service_id"), 10, 64)
	route.ServiceID = serviceID
	priority, _ := strconv.Atoi(c.PostForm("priority"))
	route.Priority = priority
	route.StripPath = c.PostForm("strip_path") == "1"
	route.PreserveHost = c.PostForm("preserve_host") == "1"

	if route.Name == "" || route.Path == "" || route.ServiceID == 0 {
		servicesList, _ := h.serviceService.GetAllActive()
		c.HTML(http.StatusBadRequest, "routes/create.html", gin.H{
			"title":    "编辑路由",
			"error":    "名称、路径和上游服务不能为空",
			"route":    route,
			"services": servicesList,
			"isEdit":   true,
		})
		return
	}

	if err := h.routeService.Update(route); err != nil {
		servicesList, _ := h.serviceService.GetAllActive()
		c.HTML(http.StatusInternalServerError, "routes/create.html", gin.H{
			"title":    "编辑路由",
			"error":    "更新失败: " + err.Error(),
			"route":    route,
			"services": servicesList,
			"isEdit":   true,
		})
		return
	}

	c.Redirect(http.StatusFound, "/routes")
}

func (h *RouteHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error", gin.H{"error": "无效的路由ID"})
		return
	}

	if err := h.routeService.Delete(id); err != nil {
		c.HTML(http.StatusInternalServerError, "error", gin.H{"error": "删除失败: " + err.Error()})
		return
	}

	c.Redirect(http.StatusFound, "/routes")
}

func (h *RouteHandler) ToggleStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Redirect(http.StatusFound, "/routes")
		return
	}

	h.routeService.ToggleStatus(id)
	c.Redirect(http.StatusFound, "/routes")
}