package middleware_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
)

func TestRequestLog(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(middleware.LogHandler{Handler: slog.NewJSONHandler(&logs, nil)}))
	t.Cleanup(func() { slog.SetDefault(previous) })

	call := func(path, requestID string) string {
		logs.Reset()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Request-Id", requestID)
		req.Header.Set("Authorization", "secret-user")
		rec := httptest.NewRecorder()
		middleware.RequestLog(http.NotFoundHandler()).ServeHTTP(rec, req)

		return rec.Header().Get("X-Request-Id")
	}

	t.Run("keeps the identifier of the caller and logs the outcome", func(t *testing.T) {
		assert.Equal(t, "request-42", call("/ads/1", "request-42"))

		var line map[string]any
		require.NoError(t, json.Unmarshal(logs.Bytes(), &line))
		assert.Equal(t, "request-42", line["request_id"])
		assert.Equal(t, "/ads/1", line["path"])
		assert.EqualValues(t, http.StatusNotFound, line["status"])
		assert.NotContains(t, logs.String(), "secret-user")
	})

	t.Run("replaces a missing or suspicious identifier", func(t *testing.T) {
		for _, sent := range []string{"", "short", "fake\nlog line"} {
			got := call("/ads/1", sent)
			assert.NotEqual(t, sent, got)
			assert.GreaterOrEqual(t, len(got), 8)
		}
	})

	t.Run("does not log health checks", func(t *testing.T) {
		call("/health", "")
		assert.Empty(t, logs.String())
	})
}
