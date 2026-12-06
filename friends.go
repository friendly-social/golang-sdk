package sdk

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

var (
	ErrFriendTokenExpired = fmt.Errorf("friend token expired")
)

type addFriendRequest struct {
	Token FriendToken `json:"token"`
}

type friendRequestRequest struct {
	UserID     UserID          `json:"userId"`
	AccessHash *UserAccessHash `json:"userAccessHash"`
}

type regenerateFriendInvitationResponse struct {
	Token FriendToken `json:"token"`
}

type addFriendResponse struct {
	Type string `json:"type"`
}

// FriendInvitation contains a friend invitation token and its expiration time.
type FriendInvitation struct {
	Token      FriendToken `json:"token"`
	Expiration time.Time   `json:"expiration"`
}

// FriendInvitationDetails makes request to add user with provided FriendToken and ID to Authorization's friends list
type FriendInvitationDetails struct {
	Nickname    Nickname        `json:"nickname"`
	Description UserDescription `json:"description"`
	Avatar      *FileDescriptor `json:"avatar"`
	Interests   Interests       `json:"interests"`
}

// GenerateFriendToken returns a friend invitation token and its expiration time for the authorized user.
func (c *Client) GenerateFriendToken(ctx context.Context, auth *Authorization) (*FriendInvitation, error) {
	var invitation FriendInvitation
	err := c.do(ctx, auth, http.MethodPost, "/friends/generate", nil, &invitation)
	if err != nil {
		return nil, fmt.Errorf("failed to generate friend token: %w", err)
	}

	return &invitation, nil
}

// AddFriend accepts a friend invitation using its token.
func (c *Client) AddFriend(ctx context.Context, auth *Authorization, token FriendToken) error {
	req := addFriendRequest{
		Token: token,
	}

	var resp addFriendResponse
	err := c.do(ctx, auth, http.MethodPost, "/friends/add", req, &resp)
	if err != nil {
		return fmt.Errorf("failed to add friend: %w", err)
	}

	switch resp.Type {
	case "Success":
		return nil
	case "FriendTokenExpired":
		return ErrFriendTokenExpired
	default:
		return fmt.Errorf("unexpected add-friend result: %q", resp.Type)
	}
}

// SendFriendRequest sends friend request from Authorization to user with provided ID and AccessHash.
func (c *Client) SendFriendRequest(ctx context.Context, auth *Authorization, userID UserID, accessHash UserAccessHash) error {
	req := friendRequestRequest{
		UserID:     userID,
		AccessHash: &accessHash,
	}

	err := c.do(ctx, auth, http.MethodPost, "/friends/request", req, nil)
	if err != nil {
		return fmt.Errorf("failed to send friend request: %w", err)
	}

	return nil
}

// DeclineFriendRequest declines Authorization's request to user with provided ID and AccessHash.
func (c *Client) DeclineFriendRequest(ctx context.Context, auth *Authorization, userID UserID, accessHash UserAccessHash) error {
	req := friendRequestRequest{
		UserID:     userID,
		AccessHash: &accessHash,
	}

	err := c.do(ctx, auth, http.MethodPost, "/friends/decline", req, nil)
	if err != nil {
		return fmt.Errorf("failed to decline friend request: %w", err)
	}

	return nil
}

// RegenerateFriendInvitation requests a replacement friend invitation token.
func (c *Client) RegenerateFriendInvitation(ctx context.Context, auth *Authorization) (FriendToken, error) {
	var response regenerateFriendInvitationResponse

	err := c.do(ctx, auth, http.MethodPost, "/friends/generate/force", nil, &response)
	if err != nil {
		return FriendToken{}, fmt.Errorf("failed to regenerate friend invitation: %w", err)
	}

	return response.Token, nil
}

// GetFriendInvitationDetails returns the profile preview associated with an invitation token.
func (c *Client) GetFriendInvitationDetails(ctx context.Context, auth *Authorization, token FriendToken) (*FriendInvitationDetails, error) {
	path := "/friends/add/details/" + url.PathEscape(token.Value())

	var details FriendInvitationDetails

	err := c.do(ctx, auth, http.MethodGet, path, nil, &details)
	if err != nil {
		return nil, fmt.Errorf("failed to get friend invitation details: %w", err)
	}

	return &details, nil
}
