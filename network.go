package sdk

import (
	"context"
	"fmt"
	"net/http"
)

// NetworkDetails represents user's network.
type NetworkDetails struct {
	Friends []UserDetails `json:"friends"`
}

// GetNetworkDetails returns details about user's network.
func (c *Client) GetNetworkDetails(ctx context.Context, auth Authorization) (NetworkDetails, error) {
	var resp NetworkDetails
	err := c.do(ctx, &auth, http.MethodGet, "/network/details", nil, &resp)
	if err != nil {
		return NetworkDetails{}, fmt.Errorf("failed to get network details: %w", err)
	}

	return resp, nil
}
