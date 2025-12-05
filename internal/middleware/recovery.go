package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go-boilerplate/internal/logger"
)

// Recovery 错误恢复中间件
type Recovery struct {
	logger *logger.Logger
}

// NewRecovery 创建新的错误恢复中间件
func NewRecovery(log *logger.Logger) *Recovery {
	return &Recovery{
		logger: log,
	}
}

// Middleware 返回Gin中间件
func (r *Recovery) Middleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		// 记录panic错误
		r.logger.LogPanic(recovered)

		// 返回错误响应
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal Server Error",
			"code":  http.StatusInternalServerError,
		})

		c.Abort()
	})
}