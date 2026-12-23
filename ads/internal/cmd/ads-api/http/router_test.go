package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHealth(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		databaseErr error
		wantStatus  int
	}{
		{"alive", "/health", nil, http.StatusOK},
		{"still alive without database", "/health", errors.New("down"), http.StatusOK},
		{"ready", "/health/ready", nil, http.StatusOK},
		{"not ready without database", "/health/ready", errors.New("down"), http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter(Usecases{CheckDatabase: func(context.Context) error { return tt.databaseErr }})
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.NotEmpty(t, rec.Header().Get("X-Request-Id"))
		})
	}
}
