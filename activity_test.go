package sdk

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestAcknowledgeActivityUnreads_Success(t *testing.T) {
	for _, status := range []int{200, 204} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			defer gock.Off()

			gock.New("https://api.getfriend.ly").
				Post("/activity/unreads/acknowledge").
				MatchHeader("Content-Type", "application/json").
				MatchHeader("X-User-Id", "1").
				MatchHeader("X-Token", "token").
				Reply(status)

			client := NewClient()
			auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
			err := client.AcknowledgeActivityUnreads(context.Background(), auth)

			require.NoError(t, err)
			require.True(t, gock.IsDone())
		})
	}
}

func TestAcknowledgeActivityUnreads_Failed(t *testing.T) {
	for _, status := range []int{401, 500} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			defer gock.Off()

			gock.New("https://api.getfriend.ly").
				Post("/activity/unreads/acknowledge").
				Reply(status).
				JSON(`{"error":"rejected"}`)

			client := NewClient()
			err := client.AcknowledgeActivityUnreads(context.Background(), nil)

			var apiError APIError
			require.ErrorAs(t, err, &apiError)
			require.Equal(t, status, apiError.Code)
			require.True(t, gock.IsDone())
		})
	}
}

func TestAcknowledgeActivityUnreads_Cancel(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/unreads/acknowledge").
		Reply(200).
		Delay(100 * time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	client := NewClient()
	err := client.AcknowledgeActivityUnreads(ctx, nil)

	require.Error(t, err)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestMarkActivityRead_Success(t *testing.T) {
	for _, status := range []int{200, 204} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			defer gock.Off()

			gock.New("https://api.getfriend.ly").
				Post("/activity/read/42").
				MatchHeader("Content-Type", "application/json").
				MatchHeader("X-User-Id", "1").
				MatchHeader("X-Token", "token").
				Reply(status)

			client := NewClient()
			auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
			err := client.MarkActivityRead(context.Background(), auth, NewActivityID(42))

			require.NoError(t, err)
			require.True(t, gock.IsDone())
		})
	}
}

func TestMarkActivityRead_Failed(t *testing.T) {
	for _, status := range []int{401, 500} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			defer gock.Off()

			gock.New("https://api.getfriend.ly").
				Post("/activity/read/42").
				Reply(status).
				JSON(`{"error":"rejected"}`)

			client := NewClient()
			err := client.MarkActivityRead(context.Background(), nil, NewActivityID(42))

			var apiError APIError
			require.ErrorAs(t, err, &apiError)
			require.Equal(t, status, apiError.Code)
			require.True(t, gock.IsDone())
		})
	}
}

func TestMarkActivityRead_Cancel(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/read/42").
		Reply(200).
		Delay(100 * time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	client := NewClient()
	err := client.MarkActivityRead(ctx, nil, NewActivityID(42))

	require.Error(t, err)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestMarkAllActivityRead_Success(t *testing.T) {
	for _, status := range []int{200, 204} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			defer gock.Off()

			gock.New("https://api.getfriend.ly").
				Post("/activity/read/all").
				MatchHeader("Content-Type", "application/json").
				MatchHeader("X-User-Id", "1").
				MatchHeader("X-Token", "token").
				Reply(status)

			client := NewClient()
			auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
			err := client.MarkAllActivityRead(context.Background(), auth)

			require.NoError(t, err)
			require.True(t, gock.IsDone())
		})
	}
}

func TestMarkAllActivityRead_Failed(t *testing.T) {
	for _, status := range []int{401, 500} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			defer gock.Off()

			gock.New("https://api.getfriend.ly").
				Post("/activity/read/all").
				Reply(status).
				JSON(`{"error":"rejected"}`)

			client := NewClient()
			err := client.MarkAllActivityRead(context.Background(), nil)

			var apiError APIError
			require.ErrorAs(t, err, &apiError)
			require.Equal(t, status, apiError.Code)
			require.True(t, gock.IsDone())
		})
	}
}

func TestMarkAllActivityRead_Cancel(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/activity/read/all").
		Reply(200).
		Delay(100 * time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	client := NewClient()
	err := client.MarkAllActivityRead(ctx, nil)

	require.Error(t, err)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}
