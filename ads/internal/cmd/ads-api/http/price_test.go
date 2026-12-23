package http

import (
	"encoding/json"
	"math"
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

func TestPriceConversion(t *testing.T) {
	t.Run("is exact in both directions, through JSON", func(t *testing.T) {
		for _, cents := range []int64{0, 1, 10, 29, 57, 1999, 14999, 25000, 123456789, domain.MaxPriceCents - 1, domain.MaxPriceCents} {
			encoded, err := json.Marshal(centsToEuros(cents))
			require.NoError(t, err)

			var euros float64
			require.NoError(t, json.Unmarshal(encoded, &euros))
			got, err := eurosToCents(euros)

			require.NoError(t, err, strconv.FormatInt(cents, 10))
			assert.Equal(t, cents, got)
		}
	})

	t.Run("refuses anything else than a valid amount", func(t *testing.T) {
		for _, euros := range []float64{-1, -0.01, 0.001, 149.999, 1_000_000_000.01, 1e300, math.NaN(), math.Inf(1)} {
			_, err := eurosToCents(euros)
			assert.Error(t, err, euros)
		}
	})
}

func TestPriceFilter(t *testing.T) {
	tests := []struct {
		query      string
		wantCents  int64
		wantFaulty string
	}{
		{"", 0, ""},
		{"min_price=149.99", 14999, ""},
		{"min_price_cents=14999", 14999, ""},
		{"min_price=1&min_price_cents=100", 0, "min_price"},
		{"min_price=cheap", 0, "min_price"},
		{"min_price=NaN", 0, "min_price"},
		{"min_price=1.234", 0, "min_price"},
		{"min_price_cents=1.5", 0, "min_price_cents"},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			q, err := url.ParseQuery(tt.query)
			require.NoError(t, err)

			cents, faulty, err := priceFilter(q, "min_price", "min_price_cents")

			assert.Equal(t, tt.wantCents, cents)
			if tt.wantFaulty == "" {
				assert.NoError(t, err)
				return
			}
			assert.Error(t, err)
			assert.Equal(t, tt.wantFaulty, faulty)
		})
	}
}
