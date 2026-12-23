package domain

import (
	"strconv"
	"time"

	commonmodel "github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/model"
)

// UserID is an alias for the shared user identifier type.
type UserID = commonmodel.UserID

// AdID uniquely identifies an Ad.
type AdID int64

// MaxPriceCents is one billion euros. Up to this amount, converting between cents and a float in euros is always exact.
const MaxPriceCents int64 = 100_000_000_000

// Ad is a classified ad published by a user.
type Ad struct {
	ID    AdID
	Title string
	// Price is in euro cents.
	Price     int64
	PhotoURL  string
	UserID    UserID
	CreatedAt time.Time
}

// AdCursor is the position of an ad in a list sorted from newest to oldest. The identifier decides between ads created at the same time.
type AdCursor struct {
	CreatedAt time.Time
	ID        AdID
}

// String returns the decimal representation of the identifier.
func (id AdID) String() string { return strconv.FormatInt(int64(id), 10) }
