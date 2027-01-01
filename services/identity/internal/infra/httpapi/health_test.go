package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakePinger struct {
	err error

	// gotDeadline is the time limit Ping received, zero if there was none.
	gotDeadline time.Duration
}

func (f *fakePinger) Ping(ctx context.Context) error {
	if deadline, ok := ctx.Deadline(); ok {
		f.gotDeadline = time.Until(deadline)
	}

	return f.err
}

func TestReadyz(t *testing.T) {
	tests := []struct {
		name       string
		pingErr    error
		wantStatus int
		wantBody   string
	}{
		{name: "database up", wantStatus: http.StatusOK, wantBody: "ok"},
		{
			name:       "database down",
			pingErr:    errors.New("connection refused to secret-host"),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   "not ready",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := Readyz(&fakePinger{err: tt.pingErr}, slog.New(slog.DiscardHandler))
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			// An exact match also proves that error details are not exposed.
			if body := strings.TrimSpace(rec.Body.String()); body != tt.wantBody {
				t.Errorf("body = %q, want %q", body, tt.wantBody)
			}
		})
	}
}

func TestReadyz_LimitsPingTime(t *testing.T) {
	db := &fakePinger{}
	handler := Readyz(db, slog.New(slog.DiscardHandler))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/readyz", nil))

	if db.gotDeadline <= 0 || db.gotDeadline > readyTimeout {
		t.Errorf("Ping() time limit = %v, want between 0 and %v", db.gotDeadline, readyTimeout)
	}
}
