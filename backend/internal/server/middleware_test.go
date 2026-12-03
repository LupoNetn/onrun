package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// newTestEngine returns a minimal engine with the supplied middleware attached.
func newTestEngine(middlewares ...gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middlewares...)
	return router
}

func TestParseAllowedOrigins(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{name: "empty", raw: "", want: nil},
		{name: "blank", raw: "   ", want: nil},
		{name: "single origin", raw: "https://app.onrun.dev", want: []string{"https://app.onrun.dev"}},
		{
			name: "multiple origins",
			raw:  "https://app.onrun.dev,https://admin.onrun.dev",
			want: []string{"https://app.onrun.dev", "https://admin.onrun.dev"},
		},
		{
			name: "trims and skips blanks",
			raw:  " https://a.dev ,, https://b.dev ",
			want: []string{"https://a.dev", "https://b.dev"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseAllowedOrigins(tt.raw)
			if len(got) != len(tt.want) {
				t.Fatalf("ParseAllowedOrigins(%q) = %v, want %v", tt.raw, got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("ParseAllowedOrigins(%q)[%d] = %q, want %q", tt.raw, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestCORSMiddlewareAllowsEveryOrigin(t *testing.T) {
	router := newTestEngine(CORSMiddleware(nil))
	router.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "https://anything.dev")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, "*")
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Fatalf("Access-Control-Allow-Credentials = %q, want it unset", got)
	}
}

func TestCORSMiddlewareAllowlist(t *testing.T) {
	allowed := []string{"https://app.onrun.dev"}

	t.Run("allowed origin is echoed back", func(t *testing.T) {
		router := newTestEngine(CORSMiddleware(allowed))
		router.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })

		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set("Origin", "https://app.onrun.dev")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://app.onrun.dev" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want the request origin", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
			t.Fatalf("Access-Control-Allow-Credentials = %q, want %q", got, "true")
		}
		if got := rec.Header().Get("Vary"); got != "Origin" {
			t.Fatalf("Vary = %q, want %q", got, "Origin")
		}
	})

	t.Run("unknown origin is not echoed back", func(t *testing.T) {
		router := newTestEngine(CORSMiddleware(allowed))
		router.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })

		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set("Origin", "https://evil.dev")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want it unset", got)
		}
	})

	t.Run("preflight request is aborted with no content", func(t *testing.T) {
		called := false
		router := newTestEngine(CORSMiddleware(allowed))
		router.POST("/ping", func(c *gin.Context) {
			called = true
			c.String(http.StatusOK, "pong")
		})

		req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
		req.Header.Set("Origin", "https://app.onrun.dev")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if called {
			t.Fatal("handler ran for a preflight request")
		}
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
		}
	})
}

func TestSlogLoggerPassesThroughStatusCode(t *testing.T) {
	router := newTestEngine(SlogLogger())
	router.GET("/boom", func(c *gin.Context) {
		c.Status(http.StatusInternalServerError)
	})
	router.GET("/ok", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	cases := []struct {
		path string
		want int
	}{
		{path: "/boom", want: http.StatusInternalServerError},
		{path: "/ok", want: http.StatusOK},
	}

	for _, tc := range cases {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path+"?probe=1", nil))

		if rec.Code != tc.want {
			t.Fatalf("%s status = %d, want %d", tc.path, rec.Code, tc.want)
		}
	}
}

func TestRequestIDGeneratesIdentifier(t *testing.T) {
	router := newTestEngine(RequestID())
	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, RequestIDFromContext(c))
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ping", nil))

	header := rec.Header().Get(RequestIDHeader)
	if header == "" {
		t.Fatal("X-Request-ID header was not set")
	}
	if len(header) != 32 {
		t.Fatalf("X-Request-ID = %q, want a 32 character identifier", header)
	}
	if body := rec.Body.String(); body != header {
		t.Fatalf("context id = %q, want header id %q", body, header)
	}
}

func TestRequestIDReusesIncomingIdentifier(t *testing.T) {
	router := newTestEngine(RequestID())
	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, RequestIDFromContext(c))
	})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set(RequestIDHeader, "client-supplied-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if got := rec.Header().Get(RequestIDHeader); got != "client-supplied-id" {
		t.Fatalf("X-Request-ID = %q, want the incoming identifier", got)
	}
	if body := rec.Body.String(); body != "client-supplied-id" {
		t.Fatalf("context id = %q, want %q", body, "client-supplied-id")
	}
}

func TestRequestIDFromContextWithoutMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	if got := RequestIDFromContext(c); got != "" {
		t.Fatalf("RequestIDFromContext() = %q, want an empty string", got)
	}
}


