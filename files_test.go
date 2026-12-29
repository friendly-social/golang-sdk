package sdk

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestGetFileURL_Success(t *testing.T) {
	descriptor := FileDescriptor{ID: NewFileID(1), AccessHash: MockFileAccessHash("hash")}
	url, err := NewClient().GetFileURL(descriptor)

	require.NoError(t, err)
	require.Equal(t, "https://api.getfriend.ly/files/download/1/hash", url)
}

func TestGetFileURL_InvalidURL(t *testing.T) {
	descriptor := FileDescriptor{ID: NewFileID(1), AccessHash: MockFileAccessHash("hash")}
	_, err := NewClient().WithBaseURL("::invalid").GetFileURL(descriptor)
	require.Error(t, err)
}

func TestUploadFile_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/files/upload", r.URL.Path)

		require.Equal(t, "1", r.Header["X-User-Id"][0])
		require.Equal(t, "token", r.Header["X-Token"][0])
		require.Equal(t, "11", r.Header["X-File-Size"][0])

		err := r.ParseMultipartForm(1 << 20)
		require.NoError(t, err)

		file, header, err := r.FormFile("file")
		require.NoError(t, err)
		require.Equal(t, "file.txt", header.Filename)
		defer file.Close() // nolint:errcheck

		data, err := io.ReadAll(file)
		require.NoError(t, err)
		require.Equal(t, "hello world", string(data))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": 123,
			"accessHash": "hash"
		}`))
	}))
	defer ts.Close()

	file := strings.NewReader("hello world")
	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	fd, err := NewClient().WithBaseURL(ts.URL).UploadFile(context.Background(), auth, "file.txt", file, file.Size())

	require.NoError(t, err)
	require.Equal(t, FileDescriptor{ID: NewFileID(123), AccessHash: MockFileAccessHash("hash")}, fd)
}

func TestUploadFile_Failed(t *testing.T) {
	_, err := NewClient().WithBaseURL("lmao").UploadFile(context.Background(), Authorization{}, "", nil, 0)
	require.Error(t, err)
}

func TestPreuploadFile_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/files/preupload", r.URL.Path)

		require.Equal(t, "11", r.Header["X-File-Size"][0])
		require.Equal(t, 0, len(r.Header["X-User-Id"]))
		require.Equal(t, 0, len(r.Header["X-Token"]))

		err := r.ParseMultipartForm(1 << 20)
		require.NoError(t, err)

		file, header, err := r.FormFile("file")
		require.NoError(t, err)
		require.Equal(t, "file.txt", header.Filename)
		defer file.Close() // nolint:errcheck

		data, err := io.ReadAll(file)
		require.NoError(t, err)
		require.Equal(t, "hello world", string(data))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": 123,
			"accessHash": "hash"
		}`))
	}))
	defer ts.Close()

	file := strings.NewReader("hello world")
	fd, err := NewClient().WithBaseURL(ts.URL).PreuploadFile(context.Background(), "file.txt", file, file.Size())

	require.NoError(t, err)
	require.Equal(t, FileDescriptor{ID: NewFileID(123), AccessHash: MockFileAccessHash("hash")}, fd)
}

func TestPreuploadFile_Truncated(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseMultipartForm(1 << 20)
		require.NoError(t, err)

		file, header, err := r.FormFile("file")
		require.NoError(t, err)
		defer file.Close() // nolint:errcheck
		require.Equal(t, "file.txt", header.Filename)

		data, err := io.ReadAll(file)
		require.NoError(t, err)
		require.Equal(t, "hello", string(data))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": 123,
			"accessHash": "hash"
		}`))
	}))
	defer ts.Close()

	file := strings.NewReader("hello world")
	fd, err := NewClient().WithBaseURL(ts.URL).send(context.Background(), nil, "/files/upload", "file.txt", file, 5)

	require.NoError(t, err)
	require.Equal(t, FileDescriptor{ID: NewFileID(123), AccessHash: MockFileAccessHash("hash")}, fd)
}

func TestPreuploadFile_Failed(t *testing.T) {
	_, err := NewClient().WithBaseURL("lmao").PreuploadFile(context.Background(), "", nil, 0)
	require.Error(t, err)
}

func TestSend_Cancel(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/files/upload").
		Reply(200).
		Delay(100 * time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	file := strings.NewReader("hello world")
	_, err := NewClient().send(ctx, nil, "/files/upload", "file.txt", file, file.Size())

	require.Error(t, err)
	require.True(t, gock.IsDone())
}

func TestSend_AlreadyClosed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	file := strings.NewReader("hello world")
	_, err := NewClient().send(ctx, nil, "/files/upload", "file.txt", file, file.Size())
	require.Error(t, err)
}

func TestSend_InvalidSize(t *testing.T) {
	file := strings.NewReader("hello world")
	_, err := NewClient().send(context.Background(), nil, "", "file.txt", file, -1)
	require.Error(t, err)
}

// START TestSend_ClosedBeforeBoundary

type cancelOnEOFReader struct {
	r      io.Reader
	cancel context.CancelFunc
}

func (r *cancelOnEOFReader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	if err == io.EOF {
		r.cancel()
	}

	return n, err
}

func TestSend_ClosedBeforeBoundary(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
	}))
	defer ts.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	file := &cancelOnEOFReader{
		r:      strings.NewReader("hello world"),
		cancel: cancel,
	}

	_, err := NewClient().WithBaseURL(ts.URL).send(ctx, nil, "/files/upload", "file.txt", file, 1)
	require.Error(t, err)
}

// END TestSend_ClosedBeforeBoundary

func TestSend_InvalidURL(t *testing.T) {
	file := strings.NewReader("hello world")
	_, err := NewClient().WithBaseURL("::invalid").send(context.Background(), nil, "/files/upload", "file.txt", file, 1)
	require.Error(t, err)
}

func TestSend_CreatingRequestFailed(t *testing.T) {
	file := strings.NewReader("hello world")
	_, err := NewClient().send(nil, nil, "/files/upload", "file.txt", file, 1) // nolint:staticcheck
	require.Error(t, err)
}

func TestDownloadFile_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/files/download/123/hash", r.URL.Path)
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write([]byte("hello"))
	}))
	defer ts.Close() // nolint:errcheck

	fd := FileDescriptor{ID: NewFileID(123), AccessHash: MockFileAccessHash("hash")}
	reader, err := NewClient().WithBaseURL(ts.URL).DownloadFile(context.Background(), fd)
	require.NoError(t, err)

	defer reader.Close() // nolint:errcheck
	data, err := io.ReadAll(reader)

	require.NoError(t, err)
	require.Equal(t, "hello", string(data))
}

func TestDownloadFile_InvalidURL(t *testing.T) {
	fd := FileDescriptor{ID: NewFileID(1), AccessHash: MockFileAccessHash("hash")}
	_, err := NewClient().WithBaseURL("::invalid").DownloadFile(context.Background(), fd)
	require.Error(t, err)
}

func TestDownloadFile_Cancel(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/files/download/123/hash").
		Reply(200).
		Delay(100 * time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	fd := FileDescriptor{ID: NewFileID(123), AccessHash: MockFileAccessHash("hash")}
	_, err := NewClient().DownloadFile(ctx, fd)

	require.Error(t, err)
	require.True(t, gock.IsDone())
}

func TestDownloadFile_Error(t *testing.T) {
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
		defer gock.Off()

		gock.New("https://api.getfriend.ly").
			Get("/files/download/123/hash").
			Reply(tc.code).
			Body(io.NopCloser(strings.NewReader(string(tc.body))))

		fd := FileDescriptor{ID: NewFileID(123), AccessHash: MockFileAccessHash("hash")}
		_, err := NewClient().DownloadFile(context.Background(), fd)

		var apiError APIError
		require.ErrorAs(t, err, &apiError)
		require.Equal(t, tc.code, apiError.Code)
		require.Equal(t, tc.body, apiError.Body)

		require.True(t, gock.IsDone())
	}
}

func TestDownloadFile_NewRequestFailed(t *testing.T) {
	fd := FileDescriptor{ID: NewFileID(123), AccessHash: MockFileAccessHash("hash")}
	_, err := NewClient().DownloadFile(nil, fd) // nolint:staticcheck
	require.Error(t, err)
}

func TestDownloadFile_FailedToReadError(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/files/download/123/hash").
		Reply(418).
		Map(func(resp *http.Response) *http.Response {
			resp.Body = io.NopCloser(&errorReader{})
			return resp
		})

	fd := FileDescriptor{ID: NewFileID(123), AccessHash: MockFileAccessHash("hash")}
	_, err := NewClient().DownloadFile(context.Background(), fd)

	require.Error(t, err)
	require.True(t, gock.IsDone())
}
