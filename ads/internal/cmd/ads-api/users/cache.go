// Package users adapts the client of the users service to the needs of the ads API.
package users

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/model"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
	usersapi "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg/api"
)

const (
	// answerTTL is how long a nickname, or the fact that a user does not exist, is remembered. A new nickname takes up to that long to show.
	answerTTL = 5 * time.Minute
	// failureTTL is how long a failure is remembered, so that an outage does not slow down every read of the same user's ads.
	failureTTL = 5 * time.Second
	// maxEntries bounds the memory used by the cache.
	maxEntries = 10_000
)

type entry struct {
	user      usersclient.User
	err       error
	expiresAt time.Time
}

// CachedClient is a UserClient remembering the users it already fetched. It is safe for concurrent use.
type CachedClient struct {
	usersclient.UserClient

	mu      sync.Mutex
	entries map[model.UserID]entry
}

// NewCachedClient returns a CachedClient in front of the given client.
func NewCachedClient(client usersclient.UserClient) *CachedClient {
	return &CachedClient{UserClient: client, entries: map[model.UserID]entry{}}
}

// GetUserByID returns the user from memory when possible, and from the users service otherwise. Failed calls are logged here, once per actual call.
func (c *CachedClient) GetUserByID(ctx context.Context, userID model.UserID) (usersclient.User, error) {
	if e, ok := c.load(userID); ok {
		return e.user, e.err
	}

	// The lock is not held during the call: a slow user must not block the others.
	user, err := c.UserClient.GetUserByID(ctx, userID)

	ttl := answerTTL
	if err != nil && !errors.Is(err, usersapi.ErrNotFound) {
		// The caller left before the answer: this says nothing about the users service.
		if ctx.Err() != nil {
			return user, err
		}

		slog.WarnContext(ctx, "unable to get user", "user_id", userID, "error", err)
		ttl = failureTTL
	}

	c.store(userID, entry{user: user, err: err, expiresAt: time.Now().Add(ttl)})

	return user, err
}

func (c *CachedClient) load(userID model.UserID) (entry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.entries[userID]

	return e, ok && time.Now().Before(e.expiresAt)
}

func (c *CachedClient) store(userID model.UserID, e entry) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Starting over when full is crude, but keeps the memory bounded without a dedicated library.
	if len(c.entries) >= maxEntries {
		clear(c.entries)
	}

	c.entries[userID] = e
}
