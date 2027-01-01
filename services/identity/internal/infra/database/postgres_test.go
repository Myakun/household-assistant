package database

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/Myakun/household-assistant/services/identity/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestBuildDSN(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.DatabaseConfig
	}{
		{
			name: "plain values",
			cfg:  config.DatabaseConfig{Host: "localhost", Port: 5432, Name: "identity", User: "identity", Password: "password"},
		},
		{
			name: "special characters",
			cfg:  config.DatabaseConfig{Host: "localhost", Port: 5432, Name: "my db?x", User: "us:er@home", Password: "p@ss/w:o?r#d% &+é"},
		},
		{
			name: "IPv6 host",
			cfg:  config.DatabaseConfig{Host: "::1", Port: 31611, Name: "identity", User: "identity", Password: "password"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.cfg.SSLMode = "disable"

			parsed, err := pgxpool.ParseConfig(buildDSN(tt.cfg))
			if err != nil {
				t.Fatalf("ParseConfig() failed: %v", err)
			}

			conn := parsed.ConnConfig
			got := config.DatabaseConfig{
				Host:     conn.Host,
				Port:     int(conn.Port),
				Name:     conn.Database,
				User:     conn.User,
				Password: conn.Password,
				SSLMode:  "disable",
			}
			if got != tt.cfg {
				t.Errorf("parsed DSN = %+v, want %+v", got, tt.cfg)
			}
		})
	}
}

func TestBuildDSN_SSLMode(t *testing.T) {
	tests := []struct {
		mode       string
		wantTLS    bool
		wantVerify bool
	}{
		{mode: "disable"},
		{mode: "require", wantTLS: true},
		{mode: "verify-full", wantTLS: true, wantVerify: true},
	}

	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			cfg := testConfig(5432)
			cfg.SSLMode = tt.mode

			parsed, err := pgxpool.ParseConfig(buildDSN(cfg))
			if err != nil {
				t.Fatalf("ParseConfig() failed: %v", err)
			}

			tlsConfig := parsed.ConnConfig.TLSConfig
			if gotTLS := tlsConfig != nil; gotTLS != tt.wantTLS {
				t.Fatalf("TLS enabled = %v, want %v", gotTLS, tt.wantTLS)
			}
			if tlsConfig == nil {
				return
			}
			if gotVerify := !tlsConfig.InsecureSkipVerify; gotVerify != tt.wantVerify {
				t.Errorf("certificate verified = %v, want %v", gotVerify, tt.wantVerify)
			}
		})
	}
}

func TestNewPool_ConnectionRefused(t *testing.T) {
	listener := listen(t)
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("closing listener: %v", err)
	}

	cfg := testConfig(port)
	pool, err := NewPool(t.Context(), cfg)
	if err == nil {
		pool.Close()
		t.Fatal("NewPool() succeeded, want error")
	}

	if !strings.Contains(err.Error(), "pinging postgres") {
		t.Errorf("NewPool() error = %v, want error containing %q", err, "pinging postgres")
	}
	if strings.Contains(err.Error(), cfg.Password) {
		t.Errorf("NewPool() error contains the password: %v", err)
	}
}

func TestNewPool_RespectsContext(t *testing.T) {
	listener := listen(t)

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	pool, err := NewPool(ctx, testConfig(listener.Addr().(*net.TCPAddr).Port))
	if err == nil {
		pool.Close()
		t.Fatal("NewPool() succeeded, want error")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("NewPool() error = %v, want %v", err, context.DeadlineExceeded)
	}
	if elapsed := time.Since(start); elapsed >= pingTimeout {
		t.Errorf("NewPool() returned after %v, want less than %v", elapsed, pingTimeout)
	}
}

func testConfig(port int) config.DatabaseConfig {
	return config.DatabaseConfig{
		Host:     "127.0.0.1",
		Port:     port,
		Name:     "test_db",
		User:     "test_user",
		Password: "test_password",
		SSLMode:  "disable",
	}
}

func listen(t *testing.T) net.Listener {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("opening listener: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	return listener
}
