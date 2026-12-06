package sdk

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestRegenerateFriendInvitation_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/generate/force").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"token":"replacement-token"}`)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	token, err := client.RegenerateFriendInvitation(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, MockFriendToken("replacement-token"), token)
	require.True(t, gock.IsDone())
}

func TestGetFriendInvitationDetails_Success(t *testing.T) {
	for _, withAvatar := range []bool{false, true} {
		name := "null avatar"
		avatarJSON := "null"
		var avatar *FileDescriptor
		if withAvatar {
			name = "with avatar"
			avatarJSON = `{"id":2,"accessHash":"file-hash"}`
			avatar = &FileDescriptor{ID: NewFileID(2), AccessHash: MockFileAccessHash("file-hash")}
		}

		t.Run(name, func(t *testing.T) {
			defer gock.Off()

			gock.New("https://api.getfriend.ly").
				Get("/friends/add/details/invite-token").
				MatchHeader("Content-Type", "application/json").
				MatchHeader("X-User-Id", "1").
				MatchHeader("X-Token", "token").
				Reply(200).
				JSON(`{"nickname":"Alice","description":"Hello","interests":["go","music"],"avatar":` + avatarJSON + `}`)

			client := NewClient()
			auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
			details, err := client.GetFriendInvitationDetails(context.Background(), auth, MockFriendToken("invite-token"))

			require.NoError(t, err)
			require.Equal(t, &FriendInvitationDetails{
				Nickname:    MockNickname("Alice"),
				Description: MockUserDescription("Hello"),
				Interests:   MockInterests([]Interest{MockInterest("go"), MockInterest("music")}),
				Avatar:      avatar,
			}, details)
			require.True(t, gock.IsDone())
		})
	}
}

func TestAddFriend_UnknownResult(t *testing.T) {
	for _, response := range []string{`{"type":"UnexpectedFailure"}`, `{}`, `{"type":null}`} {
		t.Run(response, func(t *testing.T) {
			defer gock.Off()
			gock.New("https://api.getfriend.ly").
				Post("/friends/add").
				JSON(`{"token":"invite-token"}`).
				Reply(200).
				JSON(response)

			err := NewClient().AddFriend(context.Background(), nil, MockFriendToken("invite-token"))
			require.ErrorContains(t, err, "unexpected add-friend result")
			require.NotErrorIs(t, err, ErrFriendTokenExpired)
			require.True(t, gock.IsDone())
		})
	}
}

func TestGenerateFriendToken_InvalidExpiration(t *testing.T) {
	defer gock.Off()
	gock.New("https://api.getfriend.ly").
		Post("/friends/generate").
		Reply(200).
		JSON(`{"token":"invite-token","expiration":"not-a-date"}`)

	invitation, err := NewClient().GenerateFriendToken(context.Background(), nil)
	require.Error(t, err)
	require.Nil(t, invitation)
	require.True(t, gock.IsDone())
}

// Check API failures, malformed responses, and cancellation for every invitation
// method. API failures must not pass merely because the HTTP mock mismatched.
func TestInvitationMethods_Errors(t *testing.T) {
	methods := []struct {
		name   string
		method string
		path   string
		call   func(context.Context, *Client) error
	}{
		{
			name: "generate", method: http.MethodPost, path: "/friends/generate",
			call: func(ctx context.Context, c *Client) error {
				_, err := c.GenerateFriendToken(ctx, nil)
				return err
			},
		},
		{
			name: "regenerate", method: http.MethodPost, path: "/friends/generate/force",
			call: func(ctx context.Context, c *Client) error {
				_, err := c.RegenerateFriendInvitation(ctx, nil)
				return err
			},
		},
		{
			name: "preview", method: http.MethodGet, path: "/friends/add/details/invite-token",
			call: func(ctx context.Context, c *Client) error {
				_, err := c.GetFriendInvitationDetails(ctx, nil, MockFriendToken("invite-token"))
				return err
			},
		},
		{
			name: "accept", method: http.MethodPost, path: "/friends/add",
			call: func(ctx context.Context, c *Client) error {
				return c.AddFriend(ctx, nil, MockFriendToken("invite-token"))
			},
		},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			t.Run("API failure", func(t *testing.T) {
				defer gock.Off()
				mock := gock.New("https://api.getfriend.ly").Path(method.path)
				mock.Method = method.method
				mock.Reply(400).JSON(`{"error":"rejected"}`)

				err := method.call(context.Background(), NewClient())
				var apiError APIError
				require.ErrorAs(t, err, &apiError)
				require.Equal(t, 400, apiError.Code)
				require.True(t, gock.IsDone())
			})

			t.Run("malformed JSON", func(t *testing.T) {
				defer gock.Off()
				mock := gock.New("https://api.getfriend.ly").Path(method.path)
				mock.Method = method.method
				mock.Reply(200).Body(io.NopCloser(strings.NewReader(`{"broken":`)))

				err := method.call(context.Background(), NewClient())
				require.ErrorContains(t, err, "failed to decode response")
				require.True(t, gock.IsDone())
			})

			t.Run("cancelled context", func(t *testing.T) {
				defer gock.Off()

				mock := gock.New("https://api.getfriend.ly").Path(method.path)
				mock.Method = method.method
				mock.Reply(200).Delay(100 * time.Hour)

				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
				defer cancel()

				client := NewClient()
				err := method.call(ctx, client)

				require.Error(t, err)
				require.ErrorIs(t, err, context.DeadlineExceeded)
			})
		})
	}
}
