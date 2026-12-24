package sdk

import (
	"context"
	"testing"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestGetFeedQueue_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/feed/queue").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"entries":[{"isExtendedNetwork":true,"commonFriends":[],"details":{"id":2},"isRequest":true}]}`)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	feed, err := NewClient().GetFeedQueue(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, FeedQueue{
		Entries: []FeedEntry{{
			IsRequest:         true,
			IsExtendedNetwork: true,
			CommonFriends:     []UserDetails{},
			Details:           UserDetails{ID: NewUserID(2)},
		}},
	}, feed)
	require.True(t, gock.IsDone())
}

func TestGetFeedQueue_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/feed/queue").
		Reply(400)

	_, err := NewClient().GetFeedQueue(context.Background(), Authorization{})
	require.Error(t, err)
	require.True(t, gock.IsDone())
}
