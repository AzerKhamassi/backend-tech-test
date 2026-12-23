package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestHandlerDeleteAd(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		auth       string
		usecaseErr error
		wantStatus int
		wantBody   string
	}{
		{"returns 204 on success", "/ads/42", "user-1", nil, http.StatusNoContent, ""},
		{"returns 400 when adID is not a number", "/ads/nope", "user-1", nil, http.StatusBadRequest, "INVALID_FIELD"},
		{"returns 401 without Authorization", "/ads/42", "", nil, http.StatusUnauthorized, "UNAUTHENTICATED"},
		{"returns 403 when the caller is not the owner", "/ads/42", "user-1", usecase.ErrNotOwner, http.StatusForbidden, "NOT_AD_OWNER"},
		{"returns 404 when the ad does not exist", "/ads/42", "user-1", adsdao.ErrNotFound, http.StatusNotFound, "AD_NOT_FOUND"},
		{"returns 500 and hides the cause", "/ads/42", "user-1", errors.New("db down"), http.StatusInternalServerError, "INTERNAL_ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter(Usecases{DeleteAd: func(_ context.Context, req usecase.DeleteAdRequest) error {
				assert.Equal(t, usecase.DeleteAdRequest{ID: 42, CallerID: "user-1"}, req)
				return tt.usecaseErr
			}})
			req := httptest.NewRequest(http.MethodDelete, tt.path, nil)
			req.Header.Set("Authorization", tt.auth)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.wantBody)
			assert.NotContains(t, rec.Body.String(), "db down")
		})
	}
}
