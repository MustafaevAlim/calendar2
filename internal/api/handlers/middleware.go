package handlers

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"l4.3/pkg/logger"
)

func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		logger.Info(fmt.Sprintf("%s %s %d", c.Request.Method, c.Request.URL, c.Writer.Status()))
	}
}
