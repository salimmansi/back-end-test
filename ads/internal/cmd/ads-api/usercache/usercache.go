// Package usercache avoids calling the users service on every ad read.
package usercache

import (
	"context"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/model"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
)

// Client is a UserClient keeping the users it fetched by ID in memory. Errors are never cached.
type Client struct {
	usersclient.UserClient
	users *expirable.LRU[model.UserID, usersclient.User]
}

// New wraps next with a cache of at most size users, each kept for ttl.
func New(next usersclient.UserClient, size int, ttl time.Duration) *Client {
	return &Client{
		UserClient: next,
		users:      expirable.NewLRU[model.UserID, usersclient.User](size, nil, ttl),
	}
}

// GetUserByID returns the cached user, or fetches it from the wrapped client.
func (c *Client) GetUserByID(ctx context.Context, userID model.UserID) (usersclient.User, error) {
	if user, ok := c.users.Get(userID); ok {
		return user, nil
	}

	user, err := c.UserClient.GetUserByID(ctx, userID)
	if err != nil {
		return usersclient.User{}, err
	}

	c.users.Add(userID, user)

	return user, nil
}
