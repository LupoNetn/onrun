package config

import "testing"

func TestGetEnv(t *testing.T) {
	t.Run("returns configured value", func(t *testing.T) {
		t.Setenv("ONRUN_GETENV", "from-env")

		if got := getEnv("ONRUN_GETENV", "fallback"); got != "from-env" {
			t.Fatalf("getEnv() = %q, want %q", got, "from-env")
		}
	})

	t.Run("trims surrounding whitespace", func(t *testing.T) {
		t.Setenv("ONRUN_GETENV", "  padded  ")

		if got := getEnv("ONRUN_GETENV", "fallback"); got != "padded" {
			t.Fatalf("getEnv() = %q, want %q", got, "padded")
		}
	})

	t.Run("falls back when unset", func(t *testing.T) {
		t.Setenv("ONRUN_GETENV", "")

		if got := getEnv("ONRUN_GETENV", "fallback"); got != "fallback" {
			t.Fatalf("getEnv() = %q, want %q", got, "fallback")
		}
	})
}

func TestSplitList(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{name: "empty string", raw: "", want: nil},
		{name: "whitespace only", raw: "   ", want: nil},
		{name: "single value", raw: "http://localhost:3000", want: []string{"http://localhost:3000"}},
		{
			name: "multiple values are trimmed",
			raw:  " http://localhost:3000 , http://localhost:5173 ",
			want: []string{"http://localhost:3000", "http://localhost:5173"},
		},
		{
			name: "blank entries are dropped",
			raw:  "http://a.test,,  ,http://b.test",
			want: []string{"http://a.test", "http://b.test"},
		},
		{name: "separators only", raw: ",,,", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitList(tt.raw)
			if len(got) != len(tt.want) {
				t.Fatalf("splitList(%q) = %v, want %v", tt.raw, got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("splitList(%q)[%d] = %q, want %q", tt.raw, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestLoadConfig(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/onrun?sslmode=disable")
	t.Setenv("JWT_ACCESS_SECRET", "access-secret")
	t.Setenv("JWT_REFRESH_SECRET", "refresh-secret")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000, http://localhost:5173")

	cfg := LoadConfig()

	if cfg.Port != "6060" {
		t.Errorf("Port = %q, want default %q", cfg.Port, "6060")
	}
	if cfg.AppEnv != "production" {
		t.Errorf("AppEnv = %q, want %q", cfg.AppEnv, "production")
	}
	if !cfg.IsProduction() {
		t.Error("IsProduction() = false, want true")
	}
	if cfg.JWTAccessSecret != "access-secret" {
		t.Errorf("JWTAccessSecret = %q, want %q", cfg.JWTAccessSecret, "access-secret")
	}
	if len(cfg.AllowedOrigins) != 2 {
		t.Fatalf("AllowedOrigins = %v, want 2 entries", cfg.AllowedOrigins)
	}
	if cfg.AllowedOrigins[1] != "http://localhost:5173" {
		t.Errorf("AllowedOrigins[1] = %q, want %q", cfg.AllowedOrigins[1], "http://localhost:5173")
	}
}

func TestIsProduction(t *testing.T) {
	tests := []struct {
		name string
		cfg  *Config
		want bool
	}{
		{name: "nil config", cfg: nil, want: false},
		{name: "development", cfg: &Config{AppEnv: "development"}, want: false},
		{name: "production", cfg: &Config{AppEnv: "production"}, want: true},
		{name: "production with different case", cfg: &Config{AppEnv: " Production "}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.IsProduction(); got != tt.want {
				t.Fatalf("IsProduction() = %v, want %v", got, tt.want)
			}
		})
	}
}
