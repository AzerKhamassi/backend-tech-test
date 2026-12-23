package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func newListAdsServer(fn usecase.ListAdsFunc) *httptest.Server {
	mux := http.NewServeMux()
	mux.Handle("GET /ads", handlerListAds(fn))
	return httptest.NewServer(mux)
}

func TestHandlerListAds(t *testing.T) {
	createdAt := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)

	t.Run("returns 200 with ads JSON on success", func(t *testing.T) {
		ads := []domain.Ad{
			{ID: 1, Title: "bike", Price: 5000, PhotoURL: "https://example.com/bike.jpg", UserID: "user-1", CreatedAt: createdAt},
			{ID: 2, Title: "scooter", Price: 12000, PhotoURL: "https://example.com/scooter.jpg", UserID: "user-2", CreatedAt: createdAt},
		}
		srv := newListAdsServer(func(_ context.Context, _ usecase.ListAdsRequest) (usecase.AdsPage, error) {
			return usecase.AdsPage{Ads: ads}, nil
		})
		defer srv.Close()

		resp, err := http.Get(srv.URL + "/ads")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))

		var got listAdsResponse
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&got))
		require.Len(t, got.Ads, 2)
		assert.Equal(t, int64(1), got.Ads[0].ID)
		assert.Equal(t, "bike", got.Ads[0].Title)
		assert.Equal(t, 50.0, got.Ads[0].Price)
		assert.Equal(t, int64(5000), got.Ads[0].PriceCents)
		assert.Equal(t, int64(2), got.Ads[1].ID)
	})

	t.Run("returns 200 with empty ads array when no results", func(t *testing.T) {
		srv := newListAdsServer(func(_ context.Context, _ usecase.ListAdsRequest) (usecase.AdsPage, error) {
			return usecase.AdsPage{}, nil
		})
		defer srv.Close()

		resp, err := http.Get(srv.URL + "/ads")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var got listAdsResponse
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&got))
		assert.Empty(t, got.Ads)
	})

	t.Run("forwards query params to the usecase", func(t *testing.T) {
		var received usecase.ListAdsRequest
		srv := newListAdsServer(func(_ context.Context, req usecase.ListAdsRequest) (usecase.AdsPage, error) {
			received = req
			return usecase.AdsPage{}, nil
		})
		defer srv.Close()

		resp, err := http.Get(srv.URL + "/ads?title=bike&user_id=user-3&min_price_cents=1000&max_price_cents=50000")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "bike", received.Title)
		assert.Equal(t, domain.UserID("user-3"), received.OwnerID)
		assert.Equal(t, int64(1000), received.MinPriceCents)
		assert.Equal(t, int64(50000), received.MaxPriceCents)
	})

	t.Run("returns 400 when min_price_cents is not a number", func(t *testing.T) {
		srv := newListAdsServer(func(_ context.Context, _ usecase.ListAdsRequest) (usecase.AdsPage, error) {
			t.Fatal("usecase should not be called")
			return usecase.AdsPage{}, nil
		})
		defer srv.Close()

		resp, err := http.Get(srv.URL + "/ads?min_price_cents=not-a-number")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("returns 400 when max_price_cents is not a number", func(t *testing.T) {
		srv := newListAdsServer(func(_ context.Context, _ usecase.ListAdsRequest) (usecase.AdsPage, error) {
			t.Fatal("usecase should not be called")
			return usecase.AdsPage{}, nil
		})
		defer srv.Close()

		resp, err := http.Get(srv.URL + "/ads?max_price_cents=abc")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("returns 500 when the usecase errors", func(t *testing.T) {
		srv := newListAdsServer(func(_ context.Context, _ usecase.ListAdsRequest) (usecase.AdsPage, error) {
			return usecase.AdsPage{}, errors.New("db down")
		})
		defer srv.Close()

		resp, err := http.Get(srv.URL + "/ads")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})

	t.Run("returns 400 on text the database would refuse", func(t *testing.T) {
		for _, query := range []string{"title=%00", "title=%ff", "user_id=%00"} {
			rec := httptest.NewRecorder()
			NewRouter(Usecases{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ads?"+query, nil))
			assert.Equal(t, http.StatusBadRequest, rec.Code, query)
		}
	})

	t.Run("the next cursor leads to the next page", func(t *testing.T) {
		position := domain.AdCursor{CreatedAt: createdAt.Add(123456 * time.Microsecond), ID: 42}
		var received usecase.ListAdsRequest
		router := NewRouter(Usecases{ListAds: func(_ context.Context, req usecase.ListAdsRequest) (usecase.AdsPage, error) {
			received = req
			if req.After != nil {
				return usecase.AdsPage{}, nil
			}

			return usecase.AdsPage{Next: &position}, nil
		}})

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ads?limit=20", nil))
		var first listAdsResponse
		require.NoError(t, json.NewDecoder(rec.Body).Decode(&first))
		assert.Equal(t, 20, received.Limit)
		require.NotEmpty(t, first.NextCursor)

		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ads?limit=20&cursor="+first.NextCursor, nil))
		require.NotNil(t, received.After)
		assert.Equal(t, position.ID, received.After.ID)
		assert.True(t, position.CreatedAt.Equal(received.After.CreatedAt))
		assert.NotContains(t, rec.Body.String(), "next_cursor")
	})

	t.Run("returns 400 on an invalid page", func(t *testing.T) {
		// The last cursors are "abc" and "-1:1".
		for _, query := range []string{"limit=0", "limit=-1", "limit=101", "limit=abc", "cursor=!!", "cursor=YWJj", "cursor=LTE6MQ"} {
			rec := httptest.NewRecorder()
			NewRouter(Usecases{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ads?"+query, nil))
			assert.Equal(t, http.StatusBadRequest, rec.Code, query)
		}
	})
}
