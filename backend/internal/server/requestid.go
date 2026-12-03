package server

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestIDHeader is the header used to read and propagate a request identifier.
const RequestIDHeader = "X-Request-ID"

const requestIDKey = "request_id"

// RequestID makes sure every request carries an identifier so log lines from a
// single request can be correlated. An incoming X-Request-ID is reused when the
// caller already supplied one, otherwise a random identifier is generated.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := strings.TrimSpace(c.GetHeader(RequestIDHeader))
		if id == "" {
			id = newRequestID()
		}

		c.Set(requestIDKey, id)
		c.Header(RequestIDHeader, id)

		c.Next()
	}
}

// RequestIDFromContext returns the identifier stored by the RequestID middleware.
func RequestIDFromContext(c *gin.Context) string {
	value, ok := c.Get(requestIDKey)
	if !ok {
		return ""
	}

	id, ok := value.(string)
	if !ok {
		return ""
	}
	return id
}

// newRequestID returns a random 32 character hex identifier. It falls back to a
// timestamp based identifier if the system random source is unavailable.
func newRequestID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("req-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
