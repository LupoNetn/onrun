package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// DefaultBodyLimit is the request body size allowed on API endpoints (1 MiB).
const DefaultBodyLimit int64 = 1 << 20

// BodyLimit rejects requests whose declared body is larger than maxBytes and
// wraps the reader so a lying Content-Length still cannot stream more data.
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	if maxBytes <= 0 {
		maxBytes = DefaultBodyLimit
	}

	return func(c *gin.Context) {
		if c.Request.ContentLength > maxBytes {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
				"error":     "payload_too_large",
				"max_bytes": maxBytes,
			})
			return
		}

		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		}

		c.Next()
	}
}
