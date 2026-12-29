package config

import (
	"strings"
	"testing"
)

// setRequiredEnvVars sets all required env vars with valid defaults for testing.
// Override specific vars after calling this helper.
func setRequiredEnvVars(t *testing.T) {
	t.Helper()
	t.Setenv(envHTTPPort, "8080")
}

func TestLoad_HTTPPort(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantPort int
		wantErr  string
	}{
		{name: "typical", input: "3000", wantPort: 3000},
		{name: "minimum", input: "1", wantPort: 1},
		{name: "maximum", input: "65535", wantPort: 65535},
		{name: "empty", input: "", wantErr: envHTTPPort + " is not set"},
		{name: "non-numeric", input: "abc", wantErr: "parsing environment variable " + envHTTPPort},
		{name: "negative", input: "-1", wantErr: envHTTPPort + " must be between"},
		{name: "zero", input: "0", wantErr: envHTTPPort + " must be between"},
		{name: "above maximum", input: "65536", wantErr: envHTTPPort + " must be between"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequiredEnvVars(t)
			t.Setenv(envHTTPPort, tt.input)

			cfg, err := Load()
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Load() error = %v, want error containing %q", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("Load() failed: %v", err)
			}
			if cfg.HTTPPort != tt.wantPort {
				t.Errorf("HTTPPort = %d, want %d", cfg.HTTPPort, tt.wantPort)
			}
		})
	}
}
