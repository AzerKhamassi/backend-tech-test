package usecase

import (
	"context"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

type (
	// ListAdsFunc returns the ads matching the filters, newest first.
	ListAdsFunc func(ctx context.Context, req ListAdsRequest) (AdsPage, error)

	// AdsPage is a part of the ads list. Next is the position to continue from, or nil when there is nothing left.
	AdsPage struct {
		Ads  []domain.Ad
		Next *domain.AdCursor
	}

	// ListAdsRequest describes which ads to return. A Limit of 0 returns them all, and After continues from a previous page.
	ListAdsRequest struct {
		OwnerID       domain.UserID
		MinPriceCents int64
		MaxPriceCents int64
		Title         string
		After         *domain.AdCursor
		Limit         int
	}

	listAds struct {
		adDAO adsdao.DAO
	}
)

// NewListAdsFunc returns a new ListAdsFunc.
func NewListAdsFunc(adDAO adsdao.DAO) ListAdsFunc {
	return listAds{adDAO: adDAO}.listAds
}

func (uc listAds) listAds(ctx context.Context, req ListAdsRequest) (AdsPage, error) {
	// No ad can belong to a malformed user id.
	if req.OwnerID != "" && !uuidPattern.MatchString(req.OwnerID.String()) {
		return AdsPage{}, nil
	}

	search := adsdao.SearchAdsRequest{
		OwnerID:       req.OwnerID,
		MinPriceCents: req.MinPriceCents,
		MaxPriceCents: req.MaxPriceCents,
		Title:         req.Title,
		After:         req.After,
	}
	if req.Limit > 0 {
		// One more than asked, only to know whether there is a next page.
		search.Limit = req.Limit + 1
	}

	ads, err := uc.adDAO.SearchAds(ctx, search)
	if err != nil {
		return AdsPage{}, fmt.Errorf("unable to search ads: %w", err)
	}

	if req.Limit == 0 || len(ads) <= req.Limit {
		return AdsPage{Ads: ads}, nil
	}

	ads = ads[:req.Limit]
	last := ads[len(ads)-1]

	return AdsPage{Ads: ads, Next: &domain.AdCursor{CreatedAt: last.CreatedAt, ID: last.ID}}, nil
}
