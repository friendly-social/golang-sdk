package sdk

import (
	"context"
	"strconv"
	"testing"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestGetSelfDetails_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/users/details2").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"user":{"id":1,"accessHash":"hash","nickname":"atennop","email":"atennop@example.com","description":"something","interests":["vim"],"avatar":{"id":2,"accessHash":"hash2"},"socialLink":null,"friendship":"none"},"commonFriends":[]}`)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	self, err := client.GetSelfDetails(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, UserDetails{
		ID:          NewUserID(1),
		AccessHash:  MockUserAccessHash("hash"),
		Nickname:    MockNickname("atennop"),
		Email:       &Email{"atennop@example.com"},
		Description: MockUserDescription("something"),
		Interests: MockInterests([]Interest{
			MockInterest("vim"),
		}),
		Avatar: &FileDescriptor{
			ID:         NewFileID(2),
			AccessHash: MockFileAccessHash("hash2"),
		},
		Friendship: Friendship("none"),
	}, self)
}

func TestGetSelfDetails_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/users/details2").
		Reply(400)

	client := NewClient()
	_, err := client.GetSelfDetails(context.Background(), nil)
	require.Error(t, err)
}

func TestGetUserDetails_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/users/details2/2/hash2").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"user":{"id":2,"accessHash":"hash2","nickname":"tr3ble","email":null,"description":"something2","interests":["mac"],"avatar":{"id":3,"accessHash":"hash3"},"socialLink":"https://google.com","friendship":"incomingRequest"},"commonFriends":[{"id":4,"accessHash":"hash4","nickname":"mutual","email":null,"description":"common friend","interests":["go"],"avatar":null,"socialLink":null,"friendship":"friends","isFrozen":true}]}`)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	user, err := client.GetUserDetails(context.Background(), auth, NewUserID(2), MockUserAccessHash("hash2"))

	require.NoError(t, err)
	require.Equal(t, UserDetailsResponse{
		User: UserDetails{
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
		CommonFriends: []UserDetails{{
			ID:          NewUserID(4),
			AccessHash:  MockUserAccessHash("hash4"),
			Nickname:    MockNickname("mutual"),
			Description: MockUserDescription("common friend"),
			Interests: MockInterests([]Interest{
				MockInterest("go"),
			}),
			Friendship: Friendship("friends"),
			Frozen:     true,
		}},
	}, user)
}

func TestGetUserDetails_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/users/details2/2/hash2").
		Reply(400)

	client := NewClient()
	_, err := client.GetUserDetails(context.Background(), nil, NewUserID(2), MockUserAccessHash("hash2"))
	require.Error(t, err)
}

func TestEditAccountOptions(t *testing.T) {
	cases := []struct {
		name           string
		options        []editAccountOption
		expectedBodies []string
	}{
		{
			name: "NicknameOption",
			options: []editAccountOption{
				EditNicknameOption(MockNickname("atennop")),
				EditNicknameOption(MockNickname("")),
			},
			expectedBodies: []string{
				`{"nickname":{"value":"atennop"}}`,
				`{"nickname":{"value":""}}`,
			},
		},
		{
			name: "DescriptionOption",
			options: []editAccountOption{
				EditDescriptionOption(MockUserDescription("bio")),
				EditDescriptionOption(MockUserDescription("")),
			},
			expectedBodies: []string{
				`{"description":{"value":"bio"}}`,
				`{"description":{"value":""}}`,
			},
		},
		{
			name: "InterestsOption",
			options: []editAccountOption{
				EditInterestsOption(MockInterests([]Interest{MockInterest("neovim"), MockInterest("coding")})),
				EditInterestsOption(MockInterests([]Interest{})),
			},
			expectedBodies: []string{
				`{"interests":{"value":["neovim", "coding"]}}`,
				`{"interests":{"value":[]}}`,
			},
		},
		{
			name: "AvatarOption",
			options: []editAccountOption{
				EditAvatarOption(&FileDescriptor{ID: NewFileID(10), AccessHash: MockFileAccessHash("hash")}),
				EditAvatarOption(nil),
			},
			expectedBodies: []string{
				`{"avatar":{"value":{"id":10, "accessHash":"hash"}}}`,
				`{"avatar":{"value":null}}`,
			},
		},
		{
			name: "SocialLinkOption",
			options: []editAccountOption{
				EditSocialLinkOption(MockSocialLink("https://example.com")),
				EditSocialLinkOption(MockSocialLink("")),
			},
			expectedBodies: []string{
				`{"socialLink":{"value":"https://example.com"}}`,
				`{"socialLink":{"value":""}}`,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for i := 0; i < len(tc.options); i++ {
				t.Run(tc.name+"_"+strconv.Itoa(i), func(t *testing.T) {
					defer gock.Off()

					gock.New("https://api.getfriend.ly").
						JSON(tc.expectedBodies[i]).
						Reply(200)

					c := NewClient()
					auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
					err := c.EditAccount(context.Background(), auth, tc.options[i])
					require.NoError(t, err)
				})
			}
		})
	}
}

func TestEditAccount_Empty(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Patch("/users/edit").
		Reply(200)

	c := NewClient()
	err := c.EditAccount(context.Background(), nil)

	require.NoError(t, err)
	require.False(t, gock.IsDone())
}

func TestEditAccount_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Patch("/users/edit").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		JSON(`{"nickname":{"value":"atennop"},"description":{"value":"bio"}}`).
		Reply(200)

	c := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	err := c.EditAccount(context.Background(), auth, EditNicknameOption(MockNickname("atennop")), EditDescriptionOption(MockUserDescription("bio")))
	require.NoError(t, err)
}

func TestEditAccount_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Patch("/users/edit").
		Reply(400)

	c := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	err := c.EditAccount(context.Background(), auth, EditNicknameOption(MockNickname("atennop")), EditDescriptionOption(MockUserDescription("bio")))
	require.Error(t, err)
}
