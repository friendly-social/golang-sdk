package sdk

import (
	"context"
	"net/http"
)

// NetworkDetails represents details about user's network, particularly their friends list.
type NetworkDetails struct {
	Friends []UserDetails `json:"friends"`
}

// GetNetworkDetails returns NetworkDetails structure for provided Authorization.
func (c *Client) GetNetworkDetails(ctx context.Context, auth *Authorization) (*NetworkDetails, error) {
	var network NetworkDetails
	err := c.do(ctx, auth, http.MethodGet, "/network/details", nil, &network)
	if err != nil {
		return nil, err
	}

	return &network, nil
}
