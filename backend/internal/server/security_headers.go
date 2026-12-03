package server

import "github.com/gin-gonic/gin"

// SecurityHeaders sets conservative response headers on every request.
// The API only serves JSON, so a permissive CSP is unnecessary and the
// defaults below simply stop browsers from sniffing or framing responses.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.Writer.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("Cross-Origin-Opener-Policy", "same-origin")
		header.Set("Cross-Origin-Resource-Policy", "same-origin")
		header.Set("X-Permitted-Cross-Domain-Policies", "none")

		c.Next()
	}
}
