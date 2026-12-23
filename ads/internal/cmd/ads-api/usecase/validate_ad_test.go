package usecase_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/mock"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestCreateAd_InvalidRequest(t *testing.T) {
	tests := []struct {
		name      string
		change    func(req *usecase.CreateAdRequest)
		wantField string
	}{
		{"empty title", func(r *usecase.CreateAdRequest) { r.Title = "  " }, "title"},
		{"title too long", func(r *usecase.CreateAdRequest) { r.Title = strings.Repeat("é", 201) }, "title"},
		{"title with a null character", func(r *usecase.CreateAdRequest) { r.Title = "bike\x00" }, "title"},
		{"negative price", func(r *usecase.CreateAdRequest) { r.PriceCents = -1 }, "price"},
		{"price too high", func(r *usecase.CreateAdRequest) { r.PriceCents = domain.MaxPriceCents + 1 }, "price"},
		{"missing photo", func(r *usecase.CreateAdRequest) { r.PhotoURL = "" }, "photo_url"},
		{"photo without host", func(r *usecase.CreateAdRequest) { r.PhotoURL = "https://" }, "photo_url"},
		{"photo running a script", func(r *usecase.CreateAdRequest) { r.PhotoURL = "javascript:alert(1)" }, "photo_url"},
		{"photo URL too long", func(r *usecase.CreateAdRequest) { r.PhotoURL = "https://a.fr/" + strings.Repeat("a", 2048) }, "photo_url"},
		{"malformed user id", func(r *usecase.CreateAdRequest) { r.OwnerID = "user-1" }, "Authorization"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := usecase.CreateAdRequest{Title: "bike", PriceCents: 100, PhotoURL: "https://example.com/a.jpg", OwnerID: ownerID}
			tt.change(&req)

			// The mock expects nothing: reaching the database would fail the test.
			_, err := usecase.NewCreateAdFunc(mock.New(t))(t.Context(), req)

			var invalid usecase.InvalidFieldError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.wantField, invalid.Field)
		})
	}
}
