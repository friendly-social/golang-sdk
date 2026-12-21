package sdk

import (
	"context"
	"testing"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require")

func TestAcknowledgeActivityUnreads_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/unreads/acknowledge").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}

	err := client.AcknowledgeActivityUnreads(context.Background(), auth)
	require.NoError(t, err)
}

func TestAcknowledgeActivityUnreads_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/unreads/acknowledge").
		Reply(400)

	client := NewClient()
	err := client.AcknowledgeActivityUnreads(context.Background(), nil)
	require.Error(t, err)
}

func TestMarkActivityRead_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/read/42").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}

	err := client.MarkActivityRead(context.Background(), auth, NewActivityID(42))
	require.NoError(t, err)
}

func TestMarkActivityRead_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/read/42").
		Reply(400)

	client := NewClient()
	err := client.MarkActivityRead(context.Background(), nil, NewActivityID(42))
	require.Error(t, err)
}

func TestMarkAllActivityRead_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/read/all").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200)

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}

	err := client.MarkAllActivityRead(context.Background(), auth)
	require.NoError(t, err)
}

func TestMarkAllActivityRead_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/read/all").
		Reply(400)

	client := NewClient()
	err := client.MarkAllActivityRead(context.Background(), nil)
	require.Error(t, err)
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

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	unreads, err := client.GetActivityUnreads(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, ActivityUnreadsNone{}, unreads)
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

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	unreads, err := client.GetActivityUnreads(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, ActivityUnreadsSome{ActivityID: NewActivityID(42)}, unreads)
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

	client := NewClient()
	auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
	unreads, err := client.GetActivityUnreads(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, ActivityUnreadsUnknown{}, unreads)
}

func TestGetActivityUnreads_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/activity/unreads/new").
		Reply(400)

	client := NewClient()
	_, err := client.GetActivityUnreads(context.Background(), nil)
	require.Error(t, err)
}
