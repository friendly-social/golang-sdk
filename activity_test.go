package sdk

import (
	"context"
	"testing"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestAcknowledgeActivityUnreads_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/unreads/acknowledge").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().AcknowledgeActivityUnreads(context.Background(), auth)

	require.NoError(t, err)
	require.True(t, gock.IsDone())
}

func TestAcknowledgeActivityUnreads_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/unreads/acknowledge").
		Reply(400)

	err := NewClient().AcknowledgeActivityUnreads(context.Background(), Authorization{})
	require.Error(t, err)
	require.True(t, gock.IsDone())
}

func TestMarkActivityRead_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/read/42").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().MarkActivityRead(context.Background(), auth, NewActivityID(42))

	require.NoError(t, err)
	require.True(t, gock.IsDone())
}

func TestMarkActivityRead_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/read/42").
		Reply(400)

	err := NewClient().MarkActivityRead(context.Background(), Authorization{}, NewActivityID(42))
	require.Error(t, err)
	require.True(t, gock.IsDone())
}

func TestMarkAllActivityRead_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/read/all").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().MarkAllActivityRead(context.Background(), auth)

	require.NoError(t, err)
	require.True(t, gock.IsDone())
}

func TestMarkAllActivityRead_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/read/all").
		Reply(400)

	err := NewClient().MarkAllActivityRead(context.Background(), Authorization{})
	require.Error(t, err)
	require.True(t, gock.IsDone())
}

func TestGetActivityUnreads_None(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/activity/unreads/new").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"type":"none"}`)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	unreads, err := NewClient().GetActivityUnreads(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, ActivityUnreadsNone{}, unreads)
	require.True(t, gock.IsDone())
}

func TestGetActivityUnreads_Some(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/activity/unreads/new").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"type":"some","activityId":42}`)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	unreads, err := NewClient().GetActivityUnreads(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, ActivityUnreadsSome{ActivityID: NewActivityID(42)}, unreads)
	require.True(t, gock.IsDone())
}

func TestGetActivityUnreads_Unexpected(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/activity/unreads/new").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"type":"what?"}`)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	unreads, err := NewClient().GetActivityUnreads(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, ActivityUnreadsUnknown{}, unreads)
	require.True(t, gock.IsDone())
}

func TestGetActivityUnreads_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/activity/unreads/new").
		Reply(400)

	_, err := NewClient().GetActivityUnreads(context.Background(), Authorization{})
	require.Error(t, err)
	require.True(t, gock.IsDone())
}

func TestListActivity_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/activity/list/1").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"nextId":"2","data":[{"type":"unknown","id":3}]}`)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	cursor, err := NewClient().ListActivity(context.Background(), auth, &CursorID{value: "1"})

	require.NoError(t, err)
	require.Equal(t, Cursor[ActivityDetails]{
		NextID: &CursorID{"2"},
		Data: []ActivityDetails{
			ActivityDetailsUnknown{
				ID: NewActivityID(3),
			},
		},
	}, cursor)
	require.True(t, gock.IsDone())
}

func TestListActivity_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/activity/list").
		Reply(400)

	_, err := NewClient().ListActivity(context.Background(), Authorization{}, nil)
	require.Error(t, err)
	require.True(t, gock.IsDone())
}
