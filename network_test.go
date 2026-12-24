package sdk

import (
	"context"
	"testing"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestGetNetworkDetails_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/network/details").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"friends":[{"id":2,"accessHash":"hash2","nickname":"tr3ble","description":"something2","interests":["mac"],"avatar":{"id":3,"accessHash":"hash3"},"socialLink":"https://github.com/Tr3bleee"}]}`)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	network, err := NewClient().GetNetworkDetails(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, NetworkDetails{
		Friends: []UserDetails{{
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
			SocialLink: &SocialLink{"https://github.com/Tr3bleee"},
		}},
	}, network)
	require.True(t, gock.IsDone())
}

func TestGetNetworkDetails_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/network/details").
		Reply(400)

	_, err := NewClient().GetNetworkDetails(context.Background(), Authorization{})
	require.Error(t, err)
	require.True(t, gock.IsDone())
}
