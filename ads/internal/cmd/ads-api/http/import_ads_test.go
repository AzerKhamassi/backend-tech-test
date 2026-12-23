package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestHandlerImportAds(t *testing.T) {
	const validBody = `{"ads":[
		{"title":"bike","price":50,"photo_url":"https://example.com/bike.jpg"},
		{"title":"car","price_cents":200000,"photo_url":"https://example.com/car.jpg"}]}`

	tests := []struct {
		name       string
		body       string
		auth       string
		usecaseErr error
		wantCalled bool
		wantStatus int
		wantBody   string
	}{
		{"returns 201 with all generated IDs", validBody, "user-42", nil, true, http.StatusCreated, `{"ids":[10,11]}`},
		{"returns 401 without Authorization", validBody, "", nil, false, http.StatusUnauthorized, "UNAUTHENTICATED"},
		{"returns 400 on empty body", "", "user-42", nil, false, http.StatusBadRequest, "INVALID_BODY"},
		{"returns 400 naming the ad without price", `{"ads":[{"title":"bike","price":1},{"title":"car"}]}`, "user-42", nil, false, http.StatusBadRequest, "ads[1].price"},
		{"returns 422 when the key is reused", validBody, "user-42", usecase.ErrIdempotencyKeyReused, true, http.StatusUnprocessableEntity, "IDEMPOTENCY_KEY_REUSED"},
		{"returns 500 on unexpected error", validBody, "user-42", errors.New("db down"), true, http.StatusInternalServerError, "INTERNAL_ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			router := NewRouter(Usecases{ImportAds: func(_ context.Context, req usecase.ImportAdsRequest) ([]domain.AdID, error) {
				called = true
				assert.Equal(t, usecase.ImportAdsRequest{
					OwnerID:        "user-42",
					IdempotencyKey: "key-1",
					Ads: []usecase.ImportedAd{
						{Title: "bike", PriceCents: 5000, PhotoURL: "https://example.com/bike.jpg"},
						{Title: "car", PriceCents: 200000, PhotoURL: "https://example.com/car.jpg"},
					},
				}, req)

				return []domain.AdID{10, 11}, tt.usecaseErr
			}})
			req := httptest.NewRequest(http.MethodPost, "/ads/import", strings.NewReader(tt.body))
			req.Header.Set("Authorization", tt.auth)
			req.Header.Set("Idempotency-Key", "key-1")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCalled, called)
			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
