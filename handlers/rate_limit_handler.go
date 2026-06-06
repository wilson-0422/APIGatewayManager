package handlers

import (
	"net/http"
	"strconv"

	"github.com/apigateway-manager/models"
	"github.com/apigateway-manager/services"
	"github.com/gin-gonic/gin"
)

type RateLimitHandler struct {
	service *services.RateLimitService
}

func NewRateLimitHandler() *RateLimitHandler {
	return &RateLimitHandler{
		service: services.NewRateLimitService(),
	}
}

func (h *RateLimitHandler) List(c *gin.Context) {
	limits, err := h.service.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error", gin.H{"error": "获取限流规则列表失败: " + err.Error()})
		return
	}
	c.HTML(http.StatusOK, "rate_limits/list.html", gin.H{
		"title":  "限流规则管理",
		"limits": limits,
	})
}

func (h *RateLimitHandler) CreatePage(c *gin.Context) {
	c.HTML(http.StatusOK, "rate_limits/create.html", gin.H{
		"title": "创建限流规则",
	})
}

func (h *RateLimitHandler) Create(c *gin.Context) {
	rl := &models.RateLimit{
		Name:        c.PostForm("name"),
		Description: c.PostForm("description"),
	}
	rps, _ := strconv.Atoi(c.PostForm("requests_per_second"))
	rl.RequestsPerSecond = rps
	rpm, _ := strconv.Atoi(c.PostForm("requests_per_minute"))
	rl.RequestsPerMinute = rpm
	burst, _ := strconv.Atoi(c.PostForm("burst_size"))
	rl.BurstSize = burst

	if rl.Name == "" {
		c.HTML(http.StatusBadRequest, "rate_limits/create.html", gin.H{
			"title": "创建限流规则",
			"error": "名称不能为空",
			"rl":    rl,
		})
		return
	}

	if rl.RequestsPerSecond == 0 {
		rl.RequestsPerSecond = 100
	}
	if rl.RequestsPerMinute == 0 {
		rl.RequestsPerMinute = 1000
	}
	if rl.BurstSize == 0 {
		rl.BurstSize = 200
	}

	if err := h.service.Create(rl); err != nil {
		c.HTML(http.StatusInternalServerError, "rate_limits/create.html", gin.H{
			"title": "创建限流规则",
			"error": "创建失败: " + err.Error(),
			"rl":    rl,
		})
		return
	}

	c.Redirect(http.StatusFound, "/rate-limits")
}

func (h *RateLimitHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error", gin.H{"error": "无效的限流规则ID"})
		return
	}

	if err := h.service.Delete(id); err != nil {
		c.HTML(http.StatusInternalServerError, "error", gin.H{"error": "删除失败: " + err.Error()})
		return
	}

	c.Redirect(http.StatusFound, "/rate-limits")
}

func (h *RateLimitHandler) ToggleStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Redirect(http.StatusFound, "/rate-limits")
		return
	}

	h.service.ToggleStatus(id)
	c.Redirect(http.StatusFound, "/rate-limits")
}