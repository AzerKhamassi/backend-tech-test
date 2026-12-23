package http

import (
	"errors"
	"math"
	"net/url"
	"strconv"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

var errInvalidPrice = errors.New("must be an amount in euros between 0 and 1000000000, with at most 2 decimals")

// centsToEuros converts an amount for display. Amounts are stored and compared in cents, because floats cannot be added up exactly.
func centsToEuros(cents int64) float64 {
	return float64(cents) / 100
}

func eurosToCents(euros float64) (int64, error) {
	cents := math.Round(euros * 100)
	// Written this way, the condition also refuses NaN, which is neither above nor below anything.
	if !(cents >= 0 && cents <= float64(domain.MaxPriceCents)) || cents/100 != euros {
		return 0, errInvalidPrice
	}

	return int64(cents), nil
}

// priceFilter reads a price bound given either in euros, or in cents through the deprecated parameter. It returns 0, meaning no bound, when both are absent, and the name of the faulty parameter on error.
func priceFilter(q url.Values, eurosParam, centsParam string) (cents int64, faultyParam string, err error) {
	euros, inCents := q.Get(eurosParam), q.Get(centsParam)

	switch {
	case euros != "" && inCents != "":
		return 0, eurosParam, errors.New("cannot be combined with " + centsParam)
	case euros != "":
		value, err := strconv.ParseFloat(euros, 64)
		if err != nil {
			return 0, eurosParam, errInvalidPrice
		}

		cents, err := eurosToCents(value)

		return cents, eurosParam, err
	case inCents != "":
		cents, err := strconv.ParseInt(inCents, 10, 64)
		if err != nil {
			return 0, centsParam, errors.New("must be a whole number of cents")
		}

		return cents, "", nil
	default:
		return 0, "", nil
	}
}
