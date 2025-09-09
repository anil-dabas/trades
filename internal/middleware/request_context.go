package middleware

import (
	"context"
	"time"

	ctxKeys "trades-service/pkg/context"

	"github.com/gin-gonic/gin"
)

// RequestContext adds request timestamp to context
func RequestContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Add request timestamp to context
		ctx := context.WithValue(c.Request.Context(), ctxKeys.RequestTimestampKey, time.Now().UnixMilli())
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
