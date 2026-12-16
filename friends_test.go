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

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	invitation, err := client.GenerateFriendInvitation(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, FriendInvitation{
		Token:      MockFriendToken("token2"),
		Expiration: time.Date(2026, time.December, 10, 12, 30, 0, 0, time.UTC),
	}, invitation)
}

func TestGenerateFriendInvitation_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/generate").
		Reply(400)

	client := NewClient()
	_, err := client.GenerateFriendInvitation(context.Background(), nil)
	require.Error(t, err)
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

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	invitation, err := client.RegenerateFriendInvitation(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, FriendInvitation{
		Token:      MockFriendToken("replacement-token"),
		Expiration: time.Date(2026, time.December, 10, 12, 30, 0, 0, time.UTC),
	}, invitation)
}

func TestRegenerateFriendInvitation_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/generate/force").
		Reply(400)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}

	_, err := client.RegenerateFriendInvitation(context.Background(), auth)
	require.Error(t, err)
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

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	details, err := client.GetFriendInvitationDetails(context.Background(), auth, MockFriendToken("invite-token"))

	require.NoError(t, err)
	require.Equal(t, FriendInvitationDetails{
		Nickname:    MockNickname("Alice"),
		Description: MockUserDescription("Hello"),
		Interests:   MockInterests([]Interest{MockInterest("go"), MockInterest("music")}),
		Avatar:      &FileDescriptor{ID: NewFileID(2), AccessHash: MockFileAccessHash("file-hash")},
	}, details)
}

func TestGetFriendInvitationDetails_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/friends/add/details/invite-token").
		Reply(400)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}

	_, err := client.GetFriendInvitationDetails(context.Background(), auth, MockFriendToken("invite-token"))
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

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}

	err := client.AddFriend(context.Background(), auth, MockFriendToken("invite-token"))
	require.Error(t, err)
}

func TestAddFriend_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/friends/add").
		Reply(400)

	client := NewClient()
	err := client.AddFriend(context.Background(), nil, MockFriendToken("token2"))
	require.Error(t, err)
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
