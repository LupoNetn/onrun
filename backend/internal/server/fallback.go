package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// notFoundHandler answers unknown routes with JSON instead of gin's plain text
// default so API clients always receive a predictable error shape.
func notFoundHandler(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{
		"error": "not_found",
		"path":  c.Request.URL.Path,
	})
}

// methodNotAllowedHandler answers known paths called with an unsupported verb.
func methodNotAllowedHandler(c *gin.Context) {
	c.JSON(http.StatusMethodNotAllowed, gin.H{
		"error":  "method_not_allowed",
		"method": c.Request.Method,
		"path":   c.Request.URL.Path,
	})
}
