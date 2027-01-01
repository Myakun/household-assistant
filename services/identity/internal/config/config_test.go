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
	t.Setenv(envDBHost, "localhost")
	t.Setenv(envDBPort, "5432")
	t.Setenv(envDBName, "test_db")
	t.Setenv(envDBUser, "test_user")
	t.Setenv(envDBPassword, "test_password")
	t.Setenv(envDBSSLMode, "disable")
}

func TestLoad_HTTPPort(t *testing.T) {
	setRequiredEnvVars(t)
	t.Setenv(envHTTPPort, "3000")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	if cfg.HTTPPort != 3000 {
		t.Errorf("HTTPPort = %d, want 3000", cfg.HTTPPort)
	}
}

func TestLoad_Database(t *testing.T) {
	setRequiredEnvVars(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	want := DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		Name:     "test_db",
		User:     "test_user",
		Password: "test_password",
		SSLMode:  "disable",
	}
	if cfg.Database != want {
		t.Errorf("Database = %+v, want %+v", cfg.Database, want)
	}
}

func TestLoad_InvalidDatabase(t *testing.T) {
	tests := []struct {
		name string
		key  string
	}{
		{name: "empty host", key: envDBHost},
		{name: "empty name", key: envDBName},
		{name: "empty user", key: envDBUser},
		{name: "empty password", key: envDBPassword},
		{name: "empty SSL mode", key: envDBSSLMode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequiredEnvVars(t)
			t.Setenv(tt.key, "")

			_, err := Load()
			wantErr := tt.key + " is not set"
			if err == nil || !strings.Contains(err.Error(), wantErr) {
				t.Fatalf("Load() error = %v, want error containing %q", err, wantErr)
			}
		})
	}
}

func TestValidatePort(t *testing.T) {
	tests := []struct {
		name    string
		port    int
		wantErr bool
	}{
		{name: "negative", port: -1, wantErr: true},
		{name: "zero", port: 0, wantErr: true},
		{name: "minimum", port: 1},
		{name: "maximum", port: 65535},
		{name: "above maximum", port: 65536, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePort("TEST_PORT", tt.port)
			if (err != nil) != tt.wantErr {
				t.Errorf("validatePort(%d) error = %v, wantErr %v", tt.port, err, tt.wantErr)
			}
		})
	}
}

func TestLoad_InvalidPorts(t *testing.T) {
	ports := []string{envDBPort, envHTTPPort}

	for _, key := range ports {
		tests := []struct {
			name    string
			input   string
			wantErr string
		}{
			{name: "empty", input: "", wantErr: key + " is not set"},
			{name: "non-numeric", input: "abc", wantErr: "parsing environment variable " + key},
			{name: "out of range", input: "65536", wantErr: key + " must be between"},
		}

		for _, tt := range tests {
			t.Run(key+"/"+tt.name, func(t *testing.T) {
				setRequiredEnvVars(t)
				t.Setenv(key, tt.input)

				_, err := Load()
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Load() error = %v, want error containing %q", err, tt.wantErr)
				}
			})
		}
	}
}

func TestLoad_SSLMode(t *testing.T) {
	tests := []struct {
		mode    string
		wantErr bool
	}{
		{mode: "disable"},
		{mode: "allow"},
		{mode: "prefer"},
		{mode: "require"},
		{mode: "verify-ca"},
		{mode: "verify-full"},
		{mode: "true", wantErr: true},
		{mode: "Require", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			setRequiredEnvVars(t)
			t.Setenv(envDBSSLMode, tt.mode)

			_, err := Load()
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
