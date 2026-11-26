package sdk

import (
	"context"
	"fmt"
	"net/http"
)

var (
	ErrFriendTokenExpired = fmt.Errorf("friend token expired")
)

type addFriendRequest struct {
	UserID UserID       `json:"userId"`
	Token  *FriendToken `json:"token"`
}

type friendRequestRequest struct {
	UserID     UserID          `json:"userId"`
	AccessHash *UserAccessHash `json:"userAccessHash"`
}

type generateFriendTokenResponse struct {
	Token FriendToken `json:"token"`
}

type addFriendResponse struct {
	Type string `json:"type"`
}

// GenerateFriendToken creates token for Authorization's user by which another users can add them.
func (c *Client) GenerateFriendToken(ctx context.Context, auth *Authorization) (FriendToken, error) {
	var resp generateFriendTokenResponse
	err := c.do(ctx, auth, http.MethodPost, "/friends/generate", nil, &resp)
	if err != nil {
		return FriendToken{}, fmt.Errorf("failed to generate friend token: %w", err)
	}

	return resp.Token, nil
}

// AddFriend makes request to add user with provided FriendToken and ID to Authorization's friends list.
func (c *Client) AddFriend(ctx context.Context, auth *Authorization, token FriendToken, userID UserID) error {
	req := addFriendRequest{
		UserID: userID,
		Token:  &token,
	}

	var resp addFriendResponse
	err := c.do(ctx, auth, http.MethodPost, "/friends/add", req, &resp)
	if err != nil {
		return fmt.Errorf("failed to add friend: %w", err)
	}

	if resp.Type == "FriendTokenExpired" {
		return ErrFriendTokenExpired
	}

	return nil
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
