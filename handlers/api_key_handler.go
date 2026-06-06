package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/apigateway-manager/models"
	"github.com/apigateway-manager/services"
	"github.com/gin-gonic/gin"
)

type APIKeyHandler struct {
	apiKeyService    *services.APIKeyService
	rateLimitService *services.RateLimitService
}

func NewAPIKeyHandler() *APIKeyHandler {
	return &APIKeyHandler{
		apiKeyService:    services.NewAPIKeyService(),
		rateLimitService: services.NewRateLimitService(),
	}
}

func (h *APIKeyHandler) List(c *gin.Context) {
	keys, err := h.apiKeyService.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error", gin.H{"error": "获取API密钥列表失败: " + err.Error()})
		return
	}
	c.HTML(http.StatusOK, "api_keys/list.html", gin.H{
		"title": "API密钥管理",
		"keys":  keys,
	})
}

func (h *APIKeyHandler) CreatePage(c *gin.Context) {
	rateLimits, _ := h.rateLimitService.GetAllActive()
	c.HTML(http.StatusOK, "api_keys/create.html", gin.H{
		"title":      "创建API密钥",
		"rateLimits": rateLimits,
	})
}

func (h *APIKeyHandler) Create(c *gin.Context) {
	key := &models.APIKey{
		Name: c.PostForm("name"),
	}
	rateLimitID, _ := strconv.ParseInt(c.PostForm("rate_limit_id"), 10, 64)
	key.RateLimitID = rateLimitID

	expiresStr := c.PostForm("expires_at")
	if expiresStr != "" {
		t, err := time.Parse("2006-01-02T15:04", expiresStr)
		if err == nil {
			key.ExpiresAt = &t
		}
	}

	if key.Name == "" {
		rateLimits, _ := h.rateLimitService.GetAllActive()
		c.HTML(http.StatusBadRequest, "api_keys/create.html", gin.H{
			"title":      "创建API密钥",
			"error":      "名称不能为空",
			"key":        key,
			"rateLimits": rateLimits,
		})
		return
	}

	if err := h.apiKeyService.Create(key); err != nil {
		rateLimits, _ := h.rateLimitService.GetAllActive()
		c.HTML(http.StatusInternalServerError, "api_keys/create.html", gin.H{
			"title":      "创建API密钥",
			"error":      "创建失败: " + err.Error(),
			"key":        key,
			"rateLimits": rateLimits,
		})
		return
	}

	c.Redirect(http.StatusFound, "/api-keys")
}

func (h *APIKeyHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error", gin.H{"error": "无效的密钥ID"})
		return
	}

	if err := h.apiKeyService.Delete(id); err != nil {
		c.HTML(http.StatusInternalServerError, "error", gin.H{"error": "删除失败: " + err.Error()})
		return
	}

	c.Redirect(http.StatusFound, "/api-keys")
}

func (h *APIKeyHandler) ToggleStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Redirect(http.StatusFound, "/api-keys")
		return
	}

	h.apiKeyService.ToggleStatus(id)
	c.Redirect(http.StatusFound, "/api-keys")
}