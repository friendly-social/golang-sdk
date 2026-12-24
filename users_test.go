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

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	self, err := NewClient().GetSelfDetails(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, UserDetails{
		ID:          NewUserID(1),
		AccessHash:  UserAccessHash{"hash"},
		Nickname:    Nickname{"atennop"},
		Email:       &Email{"atennop@example.com"},
		Description: UserDescription{"something"},
		Interests: Interests{[]Interest{
			{"vim"},
		}},
		Avatar: &FileDescriptor{
			ID:         NewFileID(2),
			AccessHash: MockFileAccessHash("hash2"),
		},
		Friendship: FriendshipNone,
	}, self)
	require.True(t, gock.IsDone())
}

func TestGetSelfDetails_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/users/details2").
		Reply(400)

	_, err := NewClient().GetSelfDetails(context.Background(), Authorization{})
	require.Error(t, err)
	require.True(t, gock.IsDone())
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

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	user, err := NewClient().GetUserDetails(context.Background(), auth, NewUserID(2), UserAccessHash{"hash2"})

	require.NoError(t, err)
	require.Equal(t, UserDetailsResponse{
		User: UserDetails{
			ID:          NewUserID(2),
			AccessHash:  UserAccessHash{"hash2"},
			Nickname:    Nickname{"tr3ble"},
			Description: UserDescription{"something2"},
			Interests: Interests{[]Interest{
				{"mac"},
			}},
			Avatar: &FileDescriptor{
				ID:         NewFileID(3),
				AccessHash: MockFileAccessHash("hash3"),
			},
			SocialLink: &SocialLink{"https://google.com"},
			Friendship: FriendshipIncomingRequest,
		},
		CommonFriends: []UserDetails{{
			ID:          NewUserID(4),
			AccessHash:  UserAccessHash{"hash4"},
			Nickname:    Nickname{"mutual"},
			Description: UserDescription{"common friend"},
			Interests: Interests{[]Interest{
				{"go"},
			}},
			Friendship: FriendshipFriends,
			Frozen:     true,
		}},
	}, user)
	require.True(t, gock.IsDone())
}

func TestGetUserDetails_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/users/details2/2/hash2").
		Reply(400)

	_, err := NewClient().GetUserDetails(context.Background(), Authorization{}, NewUserID(2), UserAccessHash{"hash2"})
	require.Error(t, err)
	require.True(t, gock.IsDone())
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
				EditNicknameOption(Nickname{"atennop"}),
				EditNicknameOption(Nickname{""}),
			},
			expectedBodies: []string{
				`{"nickname":{"value":"atennop"}}`,
				`{"nickname":{"value":""}}`,
			},
		},
		{
			name: "DescriptionOption",
			options: []editAccountOption{
				EditDescriptionOption(UserDescription{"bio"}),
				EditDescriptionOption(UserDescription{""}),
			},
			expectedBodies: []string{
				`{"description":{"value":"bio"}}`,
				`{"description":{"value":""}}`,
			},
		},
		{
			name: "InterestsOption",
			options: []editAccountOption{
				EditInterestsOption(Interests{[]Interest{{"neovim"}, {"coding"}}}),
				EditInterestsOption(Interests{[]Interest{}}),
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
				EditSocialLinkOption(&SocialLink{"https://example.com"}),
				EditSocialLinkOption(&SocialLink{""}),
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

					auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
					err := NewClient().EditAccount(context.Background(), auth, tc.options[i])

					require.NoError(t, err)
					require.True(t, gock.IsDone())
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

	err := NewClient().EditAccount(context.Background(), Authorization{})
	require.NoError(t, err)
	require.True(t, !gock.IsDone())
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

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().EditAccount(context.Background(), auth, EditNicknameOption(Nickname{"atennop"}), EditDescriptionOption(UserDescription{"bio"}))

	require.NoError(t, err)
	require.True(t, gock.IsDone())
}

func TestEditAccount_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Patch("/users/edit").
		Reply(400)

	err := NewClient().EditAccount(context.Background(), Authorization{}, EditNicknameOption(Nickname{"atennop"}), EditDescriptionOption(UserDescription{"bio"}))
	require.Error(t, err)
}
