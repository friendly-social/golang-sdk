package sdk

import (
	"context"
	"testing"
	"time"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestGenerateFriendToken_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/generate").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"token":"token2","expiration":"2026-12-10T12:30:00Z"}`)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	invitation, err := client.GenerateFriendToken(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, &FriendInvitation{
		Token:      MockFriendToken("token2"),
		Expiration: time.Date(2026, time.December, 10, 12, 30, 0, 0, time.UTC),
	}, invitation)
	require.True(t, gock.IsDone())
}

func TestGenerateFriendToken_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/generate").
		Reply(400)

	client := NewClient()
	_, err := client.GenerateFriendToken(context.Background(), nil)
	require.Error(t, err)
}

func TestAddFriend_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/add").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		JSON(`{"token":"token2"}`).
		Reply(200).
		JSON(`{"type":"Success"}`)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	err := client.AddFriend(context.Background(), auth, MockFriendToken("token2"))
	require.NoError(t, err)
	require.True(t, gock.IsDone())
}

func TestAddFriend_TokenExpired(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/add").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		JSON(`{"token":"token2"}`).
		Reply(200).
		JSON(`{"type":"FriendTokenExpired"}`)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	err := client.AddFriend(context.Background(), auth, MockFriendToken("token2"))

	require.ErrorIs(t, err, ErrFriendTokenExpired)
	require.True(t, gock.IsDone())
}

func TestAddFriend_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/add").
		Reply(400)

	client := NewClient()
	err := client.AddFriend(context.Background(), nil, MockFriendToken("token2"))
	var apiError APIError
	require.ErrorAs(t, err, &apiError)
	require.Equal(t, 400, apiError.Code)
	require.True(t, gock.IsDone())
}

func TestSendFriendRequest_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/request").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		JSON(`{"userId":2, "userAccessHash":"hash2"}`).
		Reply(200)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	err := client.SendFriendRequest(context.Background(), auth, NewUserID(2), MockUserAccessHash("hash2"))
	require.NoError(t, err)
}

func TestSendFriendRequest_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/request").
		Reply(400)

	client := NewClient()
	err := client.SendFriendRequest(context.Background(), nil, NewUserID(2), MockUserAccessHash("hash2"))
	require.Error(t, err)
}

func TestDeclineFriendRequest_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/decline").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		JSON(`{"userId":2, "userAccessHash":"hash2"}`).
		Reply(200)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	err := client.DeclineFriendRequest(context.Background(), auth, NewUserID(2), MockUserAccessHash("hash2"))
	require.NoError(t, err)
}

func TestDeclineFriendRequest_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/decline").
		Reply(400)

	client := NewClient()
	err := client.DeclineFriendRequest(context.Background(), nil, NewUserID(2), MockUserAccessHash("hash2"))
	require.Error(t, err)
}
