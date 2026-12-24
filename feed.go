package sdk

import (
	"context"
	"fmt"
	"net/http"
)

// FeedEntry represents a single entry from the feed.
type FeedEntry struct {
	IsRequest         bool          `json:"isRequest"`
	IsExtendedNetwork bool          `json:"isExtendedNetwork"`
	CommonFriends     []UserDetails `json:"commonFriends"`
	Details           UserDetails   `json:"details"`
}

// FeedQueue represents user's feed.
type FeedQueue struct {
	Entries []FeedEntry `json:"entries"`
}

// GetFeedQueue returns user's feed.
func (c *Client) GetFeedQueue(ctx context.Context, auth Authorization) (FeedQueue, error) {
	var feed FeedQueue
	err := c.do(ctx, &auth, http.MethodGet, "/feed/queue", nil, &feed)
	if err != nil {
		return FeedQueue{}, fmt.Errorf("failed to get feed queue: %w", err)
	}

	return feed, nil
}
