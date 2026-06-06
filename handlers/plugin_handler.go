package handlers

import (
	"net/http"
	"strconv"

	"github.com/apigateway-manager/models"
	"github.com/apigateway-manager/services"
	"github.com/gin-gonic/gin"
)

type PluginHandler struct {
	service *services.PluginService
}

func NewPluginHandler() *PluginHandler {
	return &PluginHandler{
		service: services.NewPluginService(),
	}
}

func (h *PluginHandler) List(c *gin.Context) {
	plugins, err := h.service.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error", gin.H{"error": "获取认证插件列表失败: " + err.Error()})
		return
	}
	c.HTML(http.StatusOK, "plugins/list.html", gin.H{
		"title":   "认证插件管理",
		"plugins": plugins,
	})
}

func (h *PluginHandler) CreatePage(c *gin.Context) {
	c.HTML(http.StatusOK, "plugins/create.html", gin.H{
		"title": "创建认证插件",
	})
}

func (h *PluginHandler) Create(c *gin.Context) {
	plugin := &models.AuthPlugin{
		Name:        c.PostForm("name"),
		PluginType:  c.PostForm("plugin_type"),
		ConfigJSON:  c.PostForm("config_json"),
		Description: c.PostForm("description"),
	}

	if plugin.Name == "" || plugin.PluginType == "" {
		c.HTML(http.StatusBadRequest, "plugins/create.html", gin.H{
			"title":  "创建认证插件",
			"error":  "名称和插件类型不能为空",
			"plugin": plugin,
		})
		return
	}

	if plugin.ConfigJSON == "" {
		plugin.ConfigJSON = "{}"
	}

	if err := h.service.Create(plugin); err != nil {
		c.HTML(http.StatusInternalServerError, "plugins/create.html", gin.H{
			"title":  "创建认证插件",
			"error":  "创建失败: " + err.Error(),
			"plugin": plugin,
		})
		return
	}

	c.Redirect(http.StatusFound, "/plugins")
}

func (h *PluginHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error", gin.H{"error": "无效的插件ID"})
		return
	}

	if err := h.service.Delete(id); err != nil {
		c.HTML(http.StatusInternalServerError, "error", gin.H{"error": "删除失败: " + err.Error()})
		return
	}

	c.Redirect(http.StatusFound, "/plugins")
}

func (h *PluginHandler) ToggleStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Redirect(http.StatusFound, "/plugins")
		return
	}

	h.service.ToggleStatus(id)
	c.Redirect(http.StatusFound, "/plugins")
}