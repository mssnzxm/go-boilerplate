package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go-boilerplate/internal/database"
	"go-boilerplate/internal/logger"
)

// HealthHandler 健康检查处理器
type HealthHandler struct {
	db     *database.Database
	logger *logger.Logger
	startTime time.Time
}

// NewHealthHandler 创建新的健康检查处理器
func NewHealthHandler(db *database.Database, log *logger.Logger) *HealthHandler {
	return &HealthHandler{
		db:        db,
		logger:    log,
		startTime: time.Now(),
	}
}

// HealthResponse 健康检查响应
type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Uptime    string            `json:"uptime"`
	Version   string            `json:"version"`
	Checks    map[string]string `json:"checks"`
}

// Check 健康检查端点
// @Summary 健康检查
// @Description 检查应用程序和数据库的健康状态
// @Tags health
// @Produce json
// @Success 200 {object} HealthResponse
// @Failure 503 {object} HealthResponse
// @Router /health [get]
func (h *HealthHandler) Check(c *gin.Context) {
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Uptime:    time.Since(h.startTime).String(),
		Version:   "1.0.0",
		Checks:    make(map[string]string),
	}

	// 检查数据库连接
	if h.db != nil {
		if err := h.db.Health(); err != nil {
			response.Status = "unhealthy"
			response.Checks["database"] = "unhealthy: " + err.Error()
		} else {
			response.Checks["database"] = "healthy"
		}
	} else {
		response.Checks["database"] = "not configured"
	}

	// 检查日志系统
	if h.logger != nil {
		response.Checks["logger"] = "healthy"
	} else {
		response.Checks["logger"] = "not configured"
	}

	// 设置HTTP状态码
	if response.Status == "healthy" {
		c.JSON(http.StatusOK, response)
	} else {
		c.JSON(http.StatusServiceUnavailable, response)
	}
}

// Readiness 就绪检查端点
// @Summary 就绪检查
// @Description 检查应用程序是否准备好接收流量
// @Tags health
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 503 {object} map[string]interface{}
// @Router /ready [get]
func (h *HealthHandler) Readiness(c *gin.Context) {
	// 检查关键依赖
	if h.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "not ready",
			"message": "database not configured",
		})
		return
	}

	if err := h.db.Health(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "not ready",
			"message": "database connection failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ready",
		"message": "application is ready to accept traffic",
	})
}

// Liveness 存活检查端点
// @Summary 存活检查
// @Description 检查应用程序是否存活
// @Tags health
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /live [get]
func (h *HealthHandler) Liveness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "alive",
		"timestamp": time.Now(),
		"uptime":    time.Since(h.startTime).String(),
	})
}