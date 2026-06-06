package handlers

import (
	"math"
	"net/http"
	"strconv"

	"github.com/apigateway-manager/services"
	"github.com/gin-gonic/gin"
)

type LogHandler struct {
	service *services.LogService
}

func NewLogHandler() *LogHandler {
	return &LogHandler{
		service: services.NewLogService(),
	}
}

func (h *LogHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	pageSize := 20

	logs, total, err := h.service.GetAll(page, pageSize)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error", gin.H{"error": "获取请求日志失败: " + err.Error()})
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))

	c.HTML(http.StatusOK, "logs/list.html", gin.H{
		"title":      "请求日志",
		"logs":       logs,
		"page":       page,
		"totalPages": totalPages,
		"total":      total,
	})
}

func (h *LogHandler) Detail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error", gin.H{"error": "无效的日志ID"})
		return
	}

	log, err := h.service.GetByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error", gin.H{"error": "日志不存在"})
		return
	}

	c.HTML(http.StatusOK, "logs/list.html", gin.H{
		"title":    "日志详情",
		"logEntry": log,
		"isDetail": true,
	})
}