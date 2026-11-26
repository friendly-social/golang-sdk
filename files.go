package sdk

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
)

// FileDescriptor is a helper structure for composing file's ID and AccessHash.
type FileDescriptor struct {
	ID         FileID         `json:"id"`
	AccessHash FileAccessHash `json:"accessHash"`
}

type uploadFileResponse struct {
	ID         FileID         `json:"id"`
	AccessHash FileAccessHash `json:"accessHash"`
}

// GetFileURL returns file access URL for corresponding descriptor.
func (c *Client) GetFileURL(fd *FileDescriptor) (string, error) {
	url, err := url.JoinPath(c.url, fmt.Sprintf("/files/download/%d/%s", fd.ID.value, fd.AccessHash.value))
	if err != nil {
		return "", fmt.Errorf("invalid path: %s + %s", c.url, fmt.Sprintf("/files/download/%d/%s", fd.ID.value, fd.AccessHash.value))
	}

	return url, nil
}

// DownloadFile opens connection for downloading file and returns corresponding io.ReadCloser.
func (c *Client) DownloadFile(ctx context.Context, fd *FileDescriptor) (io.ReadCloser, error) {
	url, err := c.GetFileURL(fd)
	if err != nil {
		return nil, fmt.Errorf("failed to get file URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download file: %w", err)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp.Body, nil
	}
	defer resp.Body.Close() // nolint:errcheck

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read HTTP error body")
	}

	return nil, fmt.Errorf("unexpected response: %w", APIError{Code: resp.StatusCode, Body: body})
}

// UploadFile uploads file from io.Reader to the server and returns corresponding descriptor.
// It accepts filename by which file will be saved on server, and reader from which file will be read.
func (c *Client) UploadFile(ctx context.Context, filename string, reader io.Reader) (*FileDescriptor, error) {
	pr, pw := io.Pipe()
	defer pr.Close() // nolint:errcheck

	writer := multipart.NewWriter(pw)
	filename = filepath.Base(filename)

	go func() {
		var err error
		defer func() {
			if closeErr := writer.Close(); err == nil {
				err = closeErr
			}

			_ = pw.CloseWithError(err) // will always return nil by design
		}()

		part, err := writer.CreateFormFile("file", filename)
		if err != nil {
			return
		}

		_, err = io.Copy(part, reader)
	}()

	completePath, err := url.JoinPath(c.url, "/files/upload")
	if err != nil {
		return nil, fmt.Errorf("invalid path: %s + %s", c.url, "/files/upload")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, completePath, pr)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	var resp uploadFileResponse
	err = c.execute(req, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	return &FileDescriptor{
		ID:         resp.ID,
		AccessHash: resp.AccessHash,
	}, nil
}
