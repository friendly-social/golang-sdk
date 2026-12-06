package sdk

import (
	"context"
	"fmt"
	"net/http"
)

// UserDetailsV2Response contains a user profile and, when provided by the server,
// the user's common friends with the authorized user.
type UserDetailsV2Response struct {
	User          UserDetailsV2   `json:"user"`
	CommonFriends []UserDetailsV2 `json:"commonFriends,omitempty"`
}

// UserDetails represents complete information about some user: ID, AccessHash, Nickname, Description, list of Interests and Avatar.
type UserDetails struct {
	ID          UserID          `json:"id"`
	AccessHash  UserAccessHash  `json:"accessHash"`
	Nickname    Nickname        `json:"nickname"`
	Description UserDescription `json:"description"`
	Interests   Interests       `json:"interests"`
	Avatar      *FileDescriptor `json:"avatar"`
	SocialLink  *SocialLink     `json:"socialLink"`
}

// UserDetailsV2 contains user profile information, a nullable email address,
// and the user's relationship with the authorized user.
type UserDetailsV2 struct {
	ID          UserID          `json:"id"`
	AccessHash  UserAccessHash  `json:"accessHash"`
	Nickname    Nickname        `json:"nickname"`
	Email       *Email          `json:"email"`
	Description UserDescription `json:"description"`
	Interests   Interests       `json:"interests"`
	Avatar      *FileDescriptor `json:"avatar"`
	SocialLink  *SocialLink     `json:"socialLink"`
	Friendship  Friendship      `json:"friendship"`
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

// GetSelfDetails returns UserDetails structure for provided Authorization data.
func (c *Client) GetSelfDetails(ctx context.Context, auth *Authorization) (*UserDetails, error) {
	var details UserDetails
	err := c.do(ctx, auth, http.MethodGet, "/users/details", nil, &details)
	if err != nil {
		return nil, fmt.Errorf("failed to get self details: %w", err)
	}

	return &details, nil
}

// GetSelfDetailsV2 returns the authorized user's profile using the newer details
// response format.
func (c *Client) GetSelfDetailsV2(ctx context.Context, auth *Authorization) (*UserDetailsV2Response, error) {
	var details UserDetailsV2Response
	err := c.do(ctx, auth, http.MethodGet, "/users/details2", nil, &details)
	if err != nil {
		return nil, fmt.Errorf("failed to get self details2: %w", err)
	}

	return &details, nil
}

// GetUserDetails returns UserDetails for provided user's ID and AccessHash from provided Authorization's perspective.
func (c *Client) GetUserDetails(ctx context.Context, auth *Authorization, userID UserID, accessHash UserAccessHash) (*UserDetails, error) {
	var details UserDetails
	err := c.do(ctx, auth, http.MethodGet, fmt.Sprintf("/users/details/%d/%s", userID.value, accessHash.value), nil, &details)
	if err != nil {
		return nil, fmt.Errorf("failed to get user details: %w", err)
	}

	return &details, nil
}

// GetUserDetailsV2 returns a user's profile and available common friends using
// the newer details response format, from the authorized user's perspective.
func (c *Client) GetUserDetailsV2(ctx context.Context, auth *Authorization, userID UserID, accessHash UserAccessHash) (*UserDetailsV2Response, error) {
	var details UserDetailsV2Response
	err := c.do(ctx, auth, http.MethodGet, fmt.Sprintf("/users/details2/%d/%s", userID.value, accessHash.value), nil, &details)
	if err != nil {
		return nil, fmt.Errorf("failed to get user details: %w", err)
	}

	return &details, nil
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
