package sdk

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestClients(t *testing.T) {
	t.Run("DefaultClient", func(t *testing.T) {
		client := NewClient()
		require.Equal(t, client.url, "https://api.getfriend.ly")
		require.Equal(t, client.http.Timeout, 30*time.Second)
	})

	t.Run("CustomizedClient", func(t *testing.T) {
		client := NewClient().
			WithHTTPClient(&http.Client{}).
			WithTimeout(5 * time.Second).
			WithBaseURL("https://example.com")

		require.Equal(t, client.url, "https://example.com")
		require.Equal(t, client.http, &http.Client{Timeout: 5 * time.Second})
	})
}

func TestDo_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/ping").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		JSON(`{"Field": "something interesting"}`).
		Reply(200).
		JSON(`{"Trollge": "trollge"}`)

	var resp struct{ Trollge string }
	auth := &Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().do(context.Background(), auth, http.MethodGet, "/ping", struct{ Field string }{"something interesting"}, &resp)

	require.NoError(t, err)
	require.Equal(t, struct{ Trollge string }{"trollge"}, resp)
	require.True(t, gock.IsDone())
}

func TestDo_Cancel(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/ping").
		Reply(200).
		Delay(100 * time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	err := NewClient().do(ctx, nil, http.MethodGet, "/ping", nil, nil)
	require.Error(t, err)
	require.True(t, gock.IsDone())
}

func TestDo_FailedToMarshalBody(t *testing.T) {
	err := NewClient().do(context.Background(), nil, http.MethodGet, "/ping", func() {}, nil)
	require.Error(t, err)
}

func TestDo_InvalidURL(t *testing.T) {
	err := NewClient().WithBaseURL("::invalid").do(context.Background(), nil, http.MethodGet, "/ping", nil, nil)
	require.Error(t, err)
}

func TestDo_InvalidRequest(t *testing.T) {
	err := NewClient().do(context.Background(), nil, "SOMETHING BAD!!!", "/ping", nil, nil)
	require.Error(t, err)
}

func TestDo_APIError(t *testing.T) {
	cases := []struct {
		name string
		code int
		body []byte
	}{
		{"Unauthorized", 401, []byte("invalid auth")},
		{"Forbidden", 403, []byte("you are not admin")},
		{"Not Found", 404, []byte("not found")},
		{"I'm a teapot", 418, []byte("lol")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer gock.Off()

			gock.New("https://api.getfriend.ly").
				Get("/ping").
				Reply(tc.code).
				Body(io.NopCloser(strings.NewReader(string(tc.body))))

			var apiError APIError
			err := NewClient().do(context.Background(), nil, http.MethodGet, "/ping", nil, nil)

			require.ErrorAs(t, err, &apiError)
			require.Equal(t, tc.code, apiError.Code)
			require.Equal(t, tc.body, apiError.Body)

			require.True(t, gock.IsDone())
		})
	}
}

func TestDo_InvalidResponse(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/ping").
		Reply(200).
		BodyString("bad")

	var resp any
	err := NewClient().do(context.Background(), nil, http.MethodGet, "/ping", nil, &resp)

	require.Error(t, err)
	require.True(t, gock.IsDone())
}

// START TestDo_FailedToReadError

type errorReader struct{}

func (r *errorReader) Read([]byte) (int, error) {
	return 0, fmt.Errorf("something went wrong...")
}

func TestDo_FailedToReadError(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/ping").
		Reply(418).
		Map(func(resp *http.Response) *http.Response {
			resp.Body = io.NopCloser(&errorReader{})
			return resp
		})

	err := NewClient().do(context.Background(), nil, http.MethodGet, "/ping", nil, nil)
	require.Error(t, err)
	require.True(t, gock.IsDone())
}

// END TestDo_FailedToReadError

func TestPath(t *testing.T) {
	path := path("/test/%s", `\`)
	require.Equal(t, "/test/%5C", path)
}
