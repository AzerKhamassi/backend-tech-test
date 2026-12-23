package users_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/users"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/model"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
	usersapi "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg/api"
	usersmock "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg/mock"
)

const userID = model.UserID("user-1")

// synctest runs each case with a fake clock: time.Sleep returns at once and moves time.Now forward.
func TestCachedClient(t *testing.T) {
	alice := usersclient.User{UserID: userID, Nickname: "alice"}

	tests := []struct {
		name      string
		user      usersclient.User
		err       error
		wait      time.Duration
		wantCalls int
	}{
		{"remembers a user", alice, nil, 4 * time.Minute, 1},
		{"forgets a user after a while", alice, nil, 6 * time.Minute, 2},
		{"remembers that a user does not exist", usersclient.User{}, usersapi.ErrNotFound, 4 * time.Minute, 1},
		{"remembers a failure briefly", usersclient.User{}, errors.New("timeout"), 4 * time.Second, 1},
		{"tries again soon after a failure", usersclient.User{}, errors.New("timeout"), 6 * time.Second, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				service := usersmock.New(t)
				service.On("GetUserByID", t.Context(), userID).Return(tt.user, tt.err)
				client := users.NewCachedClient(service)

				for range 2 {
					got, err := client.GetUserByID(t.Context(), userID)
					assert.Equal(t, tt.user, got)
					assert.ErrorIs(t, err, tt.err)
					time.Sleep(tt.wait)
				}

				service.AssertNumberOfCalls(t, "GetUserByID", tt.wantCalls)
			})
		})
	}

	t.Run("does not remember a call cancelled by the caller", func(t *testing.T) {
		service := usersmock.New(t)
		cancelled, cancel := context.WithCancel(t.Context())
		cancel()
		service.On("GetUserByID", cancelled, userID).Return(usersclient.User{}, context.Canceled)
		service.On("GetUserByID", t.Context(), userID).Return(alice, nil)
		client := users.NewCachedClient(service)

		_, err := client.GetUserByID(cancelled, userID)
		assert.ErrorIs(t, err, context.Canceled)

		got, err := client.GetUserByID(t.Context(), userID)
		assert.NoError(t, err)
		assert.Equal(t, alice, got)
	})
}
