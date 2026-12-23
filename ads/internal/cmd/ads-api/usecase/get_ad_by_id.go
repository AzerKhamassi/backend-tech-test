package usecase

import (
	"context"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
)

type (
	// GetAdByIDFunc returns a single ad with the name of its owner. It fails with dao.ErrNotFound when no ad matches the identifier.
	GetAdByIDFunc func(ctx context.Context, id domain.AdID) (AdWithUsername, error)

	// AdWithUsername is an ad and the name of its owner. Username is empty when it could not be found.
	AdWithUsername struct {
		domain.Ad
		Username string
	}

	getAdByID struct {
		adDAO adsdao.DAO
		users usersclient.UserClient
	}
)

// NewGetAdByIDFunc returns a GetAdByIDFunc backed by the given DAO and users client.
func NewGetAdByIDFunc(adDAO adsdao.DAO, users usersclient.UserClient) GetAdByIDFunc {
	return getAdByID{adDAO: adDAO, users: users}.getAdByID
}

func (uc getAdByID) getAdByID(ctx context.Context, id domain.AdID) (AdWithUsername, error) {
	ad, err := uc.adDAO.GetAdByID(ctx, id)
	if err != nil {
		return AdWithUsername{}, fmt.Errorf("unable to get ad %s: %w", id, err)
	}

	// The ad matters more than the name of its owner: when the users service fails, the ad is still returned.
	owner, err := uc.users.GetUserByID(ctx, ad.UserID)
	if err != nil {
		return AdWithUsername{Ad: ad}, nil
	}

	return AdWithUsername{Ad: ad, Username: owner.Nickname}, nil
}
