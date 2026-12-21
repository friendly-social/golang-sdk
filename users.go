package sdk

import (
	"context"
	"fmt"
	"net/http"
)

// UserDetailsResponse represents information about another user and his common friends from the perspective of Authorization.
type UserDetailsResponse struct {
	User          UserDetails   `json:"user"`
	CommonFriends []UserDetails `json:"commonFriends"`
}

// UserDetails represents complete information about some user.
type UserDetails struct {
	ID          UserID          `json:"id"`
	AccessHash  UserAccessHash  `json:"accessHash"`
	Nickname    Nickname        `json:"nickname"`
	Description UserDescription `json:"description"`
	Interests   Interests       `json:"interests"`
	Avatar      *FileDescriptor `json:"avatar"`
	SocialLink  *SocialLink     `json:"socialLink"`
	Email       *Email          `json:"email"`
	Friendship  Friendship      `json:"friendship"`
	Frozen      bool            `json:"isFrozen"`
}

type editAccountOption func(*editAccountRequest)

type editAccountValue[T any] struct {
	Value T `json:"value"`
}

type editAccountRequest struct {
	Nickname    *editAccountValue[Nickname]        `json:"nickname,omitempty"`
	Description *editAccountValue[UserDescription] `json:"description,omitempty"`
	Interests   *editAccountValue[Interests]       `json:"interests,omitempty"`
	Avatar      *editAccountValue[*FileDescriptor] `json:"avatar,omitempty"`
	SocialLink  *editAccountValue[*SocialLink]     `json:"socialLink,omitempty"`
}

// GetSelfDetails returns UserDetails for provided Authorization.
func (c *Client) GetSelfDetails(ctx context.Context, auth *Authorization) (UserDetails, error) {
	var resp UserDetailsResponse
	err := c.do(ctx, auth, http.MethodGet, "/users/details2", nil, &resp)
	if err != nil {
		return UserDetails{}, fmt.Errorf("failed to get self details: %w", err)
	}

	return resp.User, nil
}

// GetUserDetails returns UserDetails for provided user's ID and AccessHash from provided Authorization's perspective.
func (c *Client) GetUserDetails(ctx context.Context, auth *Authorization, userID UserID, accessHash UserAccessHash) (UserDetailsResponse, error) {
	var resp UserDetailsResponse
	err := c.do(ctx, auth, http.MethodGet, fmt.Sprintf("/users/details2/%d/%s", userID.value, accessHash.value), nil, &resp)
	if err != nil {
		return UserDetailsResponse{}, fmt.Errorf("failed to get user details: %w", err)
	}

	return resp, nil
}

// EditNicknameOption applies new Nickname for editing account request.
func EditNicknameOption(nickname Nickname) editAccountOption {
	return func(r *editAccountRequest) {
		r.Nickname = &editAccountValue[Nickname]{nickname}
	}
}

// EditDescriptionOption applies new UserDescription for editing account request.
func EditDescriptionOption(description UserDescription) editAccountOption {
	return func(r *editAccountRequest) {
		r.Description = &editAccountValue[UserDescription]{description}
	}
}

// EditInterestsOption applies new Interests for editing account request.
func EditInterestsOption(interests Interests) editAccountOption {
	return func(r *editAccountRequest) {
		r.Interests = &editAccountValue[Interests]{interests}
	}
}

// EditAvatarOption applies new Avatar for editing account request.
func EditAvatarOption(avatar *FileDescriptor) editAccountOption {
	return func(r *editAccountRequest) {
		r.Avatar = &editAccountValue[*FileDescriptor]{avatar}
	}
}

// EditSocialLinkOption applies new SocialLink for editing account request.
func EditSocialLinkOption(link *SocialLink) editAccountOption {
	return func(r *editAccountRequest) {
		r.SocialLink = &editAccountValue[*SocialLink]{link}
	}
}

// EditAccount makes request for editing Authorization's account using provided options.
func (c *Client) EditAccount(ctx context.Context, auth *Authorization, opts ...editAccountOption) error {
	if len(opts) == 0 {
		return nil
	}

	req := editAccountRequest{}
	for _, opt := range opts {
		opt(&req)
	}

	err := c.do(ctx, auth, http.MethodPatch, "/users/edit", req, nil)
	if err != nil {
		return fmt.Errorf("failed to edit account: %w", err)
	}

	return nil
}
