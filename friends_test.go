package sdk

import (
	"context"
	"testing"
	"time"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestGenerateFriendInvitation_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/generate").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"token":"token2","expiration":"2026-12-10T12:30:00Z"}`)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	invitation, err := NewClient().GenerateFriendInvitation(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, FriendInvitation{
		Token:      MockFriendToken("token2"),
		Expiration: time.Date(2026, time.December, 10, 12, 30, 0, 0, time.UTC),
	}, invitation)
	require.True(t, gock.IsDone())
}

func TestGenerateFriendInvitation_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/generate").
		Reply(400)

	_, err := NewClient().GenerateFriendInvitation(context.Background(), Authorization{})
	require.Error(t, err)
	require.True(t, gock.IsDone())
}

func TestRegenerateFriendInvitation_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/generate/force").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"token":"replacement-token","expiration":"2026-12-10T12:30:00Z"}`)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	invitation, err := NewClient().RegenerateFriendInvitation(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, FriendInvitation{
		Token:      MockFriendToken("replacement-token"),
		Expiration: time.Date(2026, time.December, 10, 12, 30, 0, 0, time.UTC),
	}, invitation)
	require.True(t, gock.IsDone())
}

func TestRegenerateFriendInvitation_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/generate/force").
		Reply(400)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	_, err := NewClient().RegenerateFriendInvitation(context.Background(), auth)

	require.Error(t, err)
	require.True(t, gock.IsDone())
}

func TestGetFriendInvitationDetails_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/friends/add/details/invite-token").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"nickname":"Alice","description":"Hello","interests":["go","music"],"avatar":{"id":2,"accessHash":"file-hash"}}`)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	details, err := NewClient().GetFriendInvitationDetails(context.Background(), auth, MockFriendToken("invite-token"))

	require.NoError(t, err)
	require.Equal(t, FriendInvitationDetails{
		Nickname:    Nickname{"Alice"},
		Description: UserDescription{"Hello"},
		Interests:   Interests{[]Interest{{"go"}, {"music"}}},
		Avatar:      &FileDescriptor{ID: NewFileID(2), AccessHash: MockFileAccessHash("file-hash")},
	}, details)
	require.True(t, gock.IsDone())
}

func TestGetFriendInvitationDetails_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/friends/add/details/invite-token").
		Reply(400)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	_, err := NewClient().GetFriendInvitationDetails(context.Background(), auth, MockFriendToken("invite-token"))

	require.Error(t, err)
	require.True(t, gock.IsDone())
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

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().AddFriend(context.Background(), auth, MockFriendToken("token2"))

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

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().AddFriend(context.Background(), auth, MockFriendToken("token2"))

	require.ErrorIs(t, err, ErrFriendTokenExpired)
	require.True(t, gock.IsDone())
}

func TestAddFriend_UnknownResult(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/add").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		JSON(`{"token":"invite-token"}`).
		Reply(200).
		JSON(`{"type":"UnexpectedFailure"}`)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().AddFriend(context.Background(), auth, MockFriendToken("invite-token"))

	require.Error(t, err)
	require.True(t, gock.IsDone())
}

func TestAddFriend_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/add").
		Reply(400)

	err := NewClient().AddFriend(context.Background(), Authorization{}, MockFriendToken("token2"))
	require.Error(t, err)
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

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().SendFriendRequest(context.Background(), auth, NewUserID(2), UserAccessHash{"hash2"})

	require.NoError(t, err)
	require.True(t, gock.IsDone())
}

func TestSendFriendRequest_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/request").
		Reply(400)

	err := NewClient().SendFriendRequest(context.Background(), Authorization{}, NewUserID(2), UserAccessHash{"hash2"})
	require.Error(t, err)
	require.True(t, gock.IsDone())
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

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().DeclineFriendRequest(context.Background(), auth, NewUserID(2), UserAccessHash{"hash2"})

	require.NoError(t, err)
	require.True(t, gock.IsDone())
}

func TestDeclineFriendRequest_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/decline").
		Reply(400)

	err := NewClient().DeclineFriendRequest(context.Background(), Authorization{}, NewUserID(2), UserAccessHash{"hash2"})
	require.Error(t, err)
	require.True(t, gock.IsDone())
}
