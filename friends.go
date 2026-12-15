package sdk

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

var (
	ErrFriendTokenExpired = fmt.Errorf("friend token expired")
)

// FriendInvitation contains a friend invitation token and its expiration time.
type FriendInvitation struct {
	Token      FriendToken `json:"token"`
	Expiration time.Time   `json:"expiration"`
}

// FriendInvitationDetails represents information about the incoming FriendInvitation.
type FriendInvitationDetails struct {
	Nickname    Nickname        `json:"nickname"`
	Description UserDescription `json:"description"`
	Interests   Interests       `json:"interests"`
	Avatar      *FileDescriptor `json:"avatar"`
}

type friendRequestRequest struct {
	UserID     UserID          `json:"userId"`
	AccessHash *UserAccessHash `json:"userAccessHash"`
}

type addFriendRequest struct {
	Token FriendToken `json:"token"`
}

type addFriendResponse struct {
	Type string `json:"type"`
}

// GenerateFriendInvitation returns a FriendInvitation for the Authorization.
func (c *Client) GenerateFriendInvitation(ctx context.Context, auth *Authorization) (FriendInvitation, error) {
	var resp FriendInvitation
	err := c.do(ctx, auth, http.MethodPost, "/friends/generate", nil, &resp)
	if err != nil {
		return FriendInvitation{}, fmt.Errorf("failed to generate friend token: %w", err)
	}

	return resp, nil
}

// RegenerateFriendInvitation returns a FriendInvitation for the Authorization which is guaranteed to be new.
func (c *Client) RegenerateFriendInvitation(ctx context.Context, auth *Authorization) (FriendInvitation, error) {
	var resp FriendInvitation

	err := c.do(ctx, auth, http.MethodPost, "/friends/generate/force", nil, &resp)
	if err != nil {
		return FriendInvitation{}, fmt.Errorf("failed to regenerate friend invitation: %w", err)
	}

	return resp, nil
}

// GetFriendInvitationDetails returns the FriendInvitationDetails associated with the FriendToken.
func (c *Client) GetFriendInvitationDetails(ctx context.Context, auth *Authorization, token FriendToken) (FriendInvitationDetails, error) {
	var resp FriendInvitationDetails
	err := c.do(ctx, auth, http.MethodGet, "/friends/add/details/"+token.Value(), nil, &resp)
	if err != nil {
		return FriendInvitationDetails{}, fmt.Errorf("failed to get friend invitation details: %w", err)
	}

	return resp, nil
}

// AddFriend accepts FriendInvitation using its FriendToken.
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
		return fmt.Errorf("unexpected result of adding friend: %q", resp.Type)
	}
}

// SendFriendRequest sends the friend request from Authorization to user with provided ID and AccessHash.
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

// DeclineFriendRequest declines the friend request from the user with provided ID and AccessHash to Authorization.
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
