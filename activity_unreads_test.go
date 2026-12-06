package sdk

import (
	"context"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestGetNewActivityUnreads_None(t *testing.T) {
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
	unreads, err := client.GetNewActivityUnreads(context.Background(), auth)

	require.NoError(t, err)
	require.Equal(t, &ActivityUnreads{Type: "none"}, unreads)
	require.True(t, gock.IsDone())
}

func TestGetNewActivityUnreads_Some(t *testing.T) {
	for _, value := range []int64{0, 42, 9007199254740993} {
		t.Run(strconv.FormatInt(value, 10), func(t *testing.T) {
			defer gock.Off()

			gock.New("https://api.getfriend.ly").
				Get("/activity/unreads/new").
				MatchHeader("Content-Type", "application/json").
				MatchHeader("X-User-Id", "1").
				MatchHeader("X-Token", "token").
				Reply(200).
				JSON(`{"type":"some","activityId":` + strconv.FormatInt(value, 10) + `}`)

			client := NewClient()
			auth := &Authorization{ID: NewUserID(1), Token: MockToken("token")}
			unreads, err := client.GetNewActivityUnreads(context.Background(), auth)

			require.NoError(t, err)
			id := NewActivityID(value)
			require.Equal(t, &ActivityUnreads{Type: "some", ActivityID: &id}, unreads)
			require.True(t, gock.IsDone())
		})
	}
}

func TestGetNewActivityUnreads_InvalidResponse(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"unknown type", `{"type":"unknown"}`},
		{"missing type", `{}`},
		{"null type", `{"type":null}`},
		{"missing type with ID", `{"activityId":42}`},
		{"some without ID", `{"type":"some"}`},
		{"some with null ID", `{"type":"some","activityId":null}`},
		{"none with ID", `{"type":"none","activityId":42}`},
		{"none with zero ID", `{"type":"none","activityId":0}`},
		{"null response", `null`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer gock.Off()

			gock.New("https://api.getfriend.ly").
				Get("/activity/unreads/new").
				Reply(200).
				JSON(tc.body)

			client := NewClient()
			unreads, err := client.GetNewActivityUnreads(context.Background(), nil)

			require.Error(t, err)
			require.Nil(t, unreads)
			require.True(t, gock.IsDone())
		})
	}
}

func TestGetNewActivityUnreads_InvalidJSON(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"malformed JSON", `{"type":`},
		{"empty body", ``},
		{"numeric type", `{"type":42}`},
		{"string ID", `{"type":"some","activityId":"42"}`},
		{"fractional ID", `{"type":"some","activityId":1.5}`},
		{"overflowing ID", `{"type":"some","activityId":9223372036854775808}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer gock.Off()

			gock.New("https://api.getfriend.ly").
				Get("/activity/unreads/new").
				Reply(200).
				Body(io.NopCloser(strings.NewReader(tc.body)))

			client := NewClient()
			unreads, err := client.GetNewActivityUnreads(context.Background(), nil)

			require.ErrorContains(t, err, "failed to decode response")
			require.Nil(t, unreads)
			require.True(t, gock.IsDone())
		})
	}
}

func TestGetNewActivityUnreads_Failed(t *testing.T) {
	for _, status := range []int{401, 500} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			defer gock.Off()

			gock.New("https://api.getfriend.ly").
				Get("/activity/unreads/new").
				Reply(status).
				JSON(`{"error":"rejected"}`)

			client := NewClient()
			unreads, err := client.GetNewActivityUnreads(context.Background(), nil)

			var apiError APIError
			require.ErrorAs(t, err, &apiError)
			require.Equal(t, status, apiError.Code)
			require.Nil(t, unreads)
			require.True(t, gock.IsDone())
		})
	}
}

func TestGetNewActivityUnreads_Cancel(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/activity/unreads/new").
		Reply(200).
		Delay(100 * time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	client := NewClient()
	unreads, err := client.GetNewActivityUnreads(ctx, nil)

	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Nil(t, unreads)
}
