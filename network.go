package sdk

import (
	"context"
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
		return NetworkDetails{}, err
	}

	return resp, nil
}
