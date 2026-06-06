package handlers

import (
	"net/http"
	"strconv"

	"github.com/apigateway-manager/models"
	"github.com/apigateway-manager/services"
	"github.com/gin-gonic/gin"
)

type ServiceHandler struct {
	service *services.ServiceService
}

func NewServiceHandler() *ServiceHandler {
	return &ServiceHandler{
		service: services.NewServiceService(),
	}
}

func (h *ServiceHandler) List(c *gin.Context) {
	servicesList, err := h.service.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error", gin.H{"error": "获取服务列表失败: " + err.Error()})
		return
	}
	c.HTML(http.StatusOK, "services/list.html", gin.H{
		"title":    "上游服务管理",
		"services": servicesList,
	})
}

func (h *ServiceHandler) CreatePage(c *gin.Context) {
	c.HTML(http.StatusOK, "services/create.html", gin.H{
		"title": "创建上游服务",
	})
}

func (h *ServiceHandler) Create(c *gin.Context) {
	svc := &models.Service{
		Name:                c.PostForm("name"),
		Description:         c.PostForm("description"),
		Protocol:            c.PostForm("protocol"),
		Host:                c.PostForm("host"),
		HealthCheckPath:     c.PostForm("health_check_path"),
	}
	port, _ := strconv.Atoi(c.PostForm("port"))
	svc.Port = port
	interval, _ := strconv.Atoi(c.PostForm("health_check_interval"))
	svc.HealthCheckInterval = interval
	timeout, _ := strconv.Atoi(c.PostForm("timeout"))
	svc.Timeout = timeout
	retries, _ := strconv.Atoi(c.PostForm("retries"))
	svc.Retries = retries

	if svc.Name == "" || svc.Host == "" {
		c.HTML(http.StatusBadRequest, "services/create.html", gin.H{
			"title": "创建上游服务",
			"error": "名称和主机地址不能为空",
			"svc":   svc,
		})
		return
	}

	if svc.Protocol == "" {
		svc.Protocol = "http"
	}
	if svc.Port == 0 {
		svc.Port = 80
	}
	if svc.HealthCheckPath == "" {
		svc.HealthCheckPath = "/health"
	}
	if svc.HealthCheckInterval == 0 {
		svc.HealthCheckInterval = 30
	}
	if svc.Timeout == 0 {
		svc.Timeout = 30
	}
	if svc.Retries == 0 {
		svc.Retries = 3
	}

	if err := h.service.Create(svc); err != nil {
		c.HTML(http.StatusInternalServerError, "services/create.html", gin.H{
			"title": "创建上游服务",
			"error": "创建失败: " + err.Error(),
			"svc":   svc,
		})
		return
	}

	c.Redirect(http.StatusFound, "/services")
}

func (h *ServiceHandler) Detail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error", gin.H{"error": "无效的服务ID"})
		return
	}

	svc, err := h.service.GetByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error", gin.H{"error": "服务不存在"})
		return
	}

	c.HTML(http.StatusOK, "services/detail.html", gin.H{
		"title":   svc.Name + " - 服务详情",
		"service": svc,
	})
}

func (h *ServiceHandler) EditPage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error", gin.H{"error": "无效的服务ID"})
		return
	}

	svc, err := h.service.GetByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error", gin.H{"error": "服务不存在"})
		return
	}

	c.HTML(http.StatusOK, "services/create.html", gin.H{
		"title":   "编辑服务 - " + svc.Name,
		"svc":     svc,
		"isEdit":  true,
	})
}

func (h *ServiceHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error", gin.H{"error": "无效的服务ID"})
		return
	}

	svc, err := h.service.GetByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error", gin.H{"error": "服务不存在"})
		return
	}

	svc.Name = c.PostForm("name")
	svc.Description = c.PostForm("description")
	svc.Protocol = c.PostForm("protocol")
	svc.Host = c.PostForm("host")
	svc.HealthCheckPath = c.PostForm("health_check_path")
	port, _ := strconv.Atoi(c.PostForm("port"))
	svc.Port = port
	interval, _ := strconv.Atoi(c.PostForm("health_check_interval"))
	svc.HealthCheckInterval = interval
	timeout, _ := strconv.Atoi(c.PostForm("timeout"))
	svc.Timeout = timeout
	retries, _ := strconv.Atoi(c.PostForm("retries"))
	svc.Retries = retries

	if svc.Name == "" || svc.Host == "" {
		c.HTML(http.StatusBadRequest, "services/create.html", gin.H{
			"title":  "编辑服务",
			"error":  "名称和主机地址不能为空",
			"svc":    svc,
			"isEdit": true,
		})
		return
	}

	if err := h.service.Update(svc); err != nil {
		c.HTML(http.StatusInternalServerError, "services/create.html", gin.H{
			"title":  "编辑服务",
			"error":  "更新失败: " + err.Error(),
			"svc":    svc,
			"isEdit": true,
		})
		return
	}

	c.Redirect(http.StatusFound, "/services")
}

func (h *ServiceHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error", gin.H{"error": "无效的服务ID"})
		return
	}

	if err := h.service.Delete(id); err != nil {
		c.HTML(http.StatusInternalServerError, "error", gin.H{"error": "删除失败: " + err.Error()})
		return
	}

	c.Redirect(http.StatusFound, "/services")
}

func (h *ServiceHandler) ToggleStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Redirect(http.StatusFound, "/services")
		return
	}

	h.service.ToggleStatus(id)
	c.Redirect(http.StatusFound, "/services")
}