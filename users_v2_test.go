package sdk

import (
	"context"
	"testing"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestGetSelfDetailsV2_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/users/details2").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{
			"user": {
				"id": 1,
				"accessHash": "hash",
				"nickname": "atennop",
				"email": "atennop@example.com",
				"description": "something",
				"interests": ["vim"],
				"avatar": {"id": 2, "accessHash": "hash2"},
				"socialLink": null,
				"friendship": "none"
			},
			"commonFriends": []
		}`)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	self, err := client.GetSelfDetailsV2(context.Background(), auth)

	require.NoError(t, err)
	email := MockEmail("atennop@example.com")
	require.Equal(t, &UserDetailsV2Response{
		User: UserDetailsV2{
			ID:          NewUserID(1),
			AccessHash:  MockUserAccessHash("hash"),
			Nickname:    MockNickname("atennop"),
			Email:       &email,
			Description: MockUserDescription("something"),
			Interests: MockInterests([]Interest{
				MockInterest("vim"),
			}),
			Avatar: &FileDescriptor{
				ID:         NewFileID(2),
				AccessHash: MockFileAccessHash("hash2"),
			},
			Friendship: Friendship("none"),
		},
		CommonFriends: []UserDetailsV2{},
	}, self)
	require.True(t, gock.IsDone())
}

func TestGetSelfDetailsV2_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/users/details2").
		Reply(400)

	client := NewClient()
	_, err := client.GetSelfDetailsV2(context.Background(), nil)
	var apiError APIError
	require.ErrorAs(t, err, &apiError)
	require.Equal(t, 400, apiError.Code)
	require.True(t, gock.IsDone())
}

func TestGetUserDetailsV2_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/users/details2/2/hash2").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{
			"user": {
				"id": 2,
				"accessHash": "hash2",
				"nickname": "tr3ble",
				"email": null,
				"description": "something2",
				"interests": ["mac"],
				"avatar": {"id": 3, "accessHash": "hash3"},
				"socialLink": "https://google.com",
				"friendship": "incomingRequest"
			},
			"commonFriends": [{
				"id": 4,
				"accessHash": "hash4",
				"nickname": "mutual",
				"email": null,
				"description": "common friend",
				"interests": ["go"],
				"avatar": null,
				"socialLink": null,
				"friendship": "friends"
			}]
		}`)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	user, err := client.GetUserDetailsV2(context.Background(), auth, NewUserID(2), MockUserAccessHash("hash2"))

	require.NoError(t, err)
	require.Equal(t, &UserDetailsV2Response{
		User: UserDetailsV2{
			ID:          NewUserID(2),
			AccessHash:  MockUserAccessHash("hash2"),
			Nickname:    MockNickname("tr3ble"),
			Description: MockUserDescription("something2"),
			Interests: MockInterests([]Interest{
				MockInterest("mac"),
			}),
			Avatar: &FileDescriptor{
				ID:         NewFileID(3),
				AccessHash: MockFileAccessHash("hash3"),
			},
			SocialLink: MockSocialLink("https://google.com"),
			Friendship: Friendship("incomingRequest"),
		},
		CommonFriends: []UserDetailsV2{
			{
				ID:          NewUserID(4),
				AccessHash:  MockUserAccessHash("hash4"),
				Nickname:    MockNickname("mutual"),
				Description: MockUserDescription("common friend"),
				Interests: MockInterests([]Interest{
					MockInterest("go"),
				}),
				Friendship: Friendship("friends"),
			},
		},
	}, user)
	require.True(t, gock.IsDone())
}

func TestGetUserDetailsV2_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/users/details2/2/hash2").
		Reply(400)

	client := NewClient()
	_, err := client.GetUserDetailsV2(context.Background(), nil, NewUserID(2), MockUserAccessHash("hash2"))
	var apiError APIError
	require.ErrorAs(t, err, &apiError)
	require.Equal(t, 400, apiError.Code)
	require.True(t, gock.IsDone())
}
