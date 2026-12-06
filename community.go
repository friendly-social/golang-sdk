package sdk

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const (
	CommunityPostTypePlain   = "plain"
	CommunityPostTypeDeleted = "deleted"

	CommunityReplyTypeSingle = "single"
	CommunityReplyTypeThread = "thread"
)

type CommunityPostDetailsResponse struct {
	Post     CommunityPostDetails       `json:"post"`
	Replies  Cursor[CommunityPostReply] `json:"replies"`
	Upstream []CommunityPostDetails     `json:"upstream"`
}

type CommunityPostReply struct {
	Type   string                 `json:"type"`
	Post   *CommunityPostDetails  `json:"post,omitempty"`
	Thread []CommunityPostDetails `json:"thread,omitempty"`
}

type CommunityPostDetails struct {
	Type          string                  `json:"type"`
	ID            CommunityPostID         `json:"id"`
	AccessHash    CommunityPostAccessHash `json:"accessHash"`
	Instant       time.Time               `json:"instant"`
	Private       bool                    `json:"private"`
	ReplyPreviews []UserDetailsV2         `json:"replyPreviews"`
	NewUnreadID   *CommunityPostID        `json:"newUnreadId"`
	Rich          *RichDetails            `json:"rich"`
	Owner         *UserDetailsV2          `json:"owner"`
	Edited        *bool                   `json:"edited"`
}

type CommunityPostDescriptor struct {
	ID         CommunityPostID         `json:"id"`
	AccessHash CommunityPostAccessHash `json:"accessHash"`
}

type CommunityPostDetailsPlain struct {
	ID            CommunityPostID         `json:"id"`
	AccessHash    CommunityPostAccessHash `json:"accessHash"`
	Instant       time.Time               `json:"instant"`
	Private       bool                    `json:"private"`
	ReplyPreviews []UserDetailsV2         `json:"replyPreviews"`
	NewUnreadID   *CommunityPostID        `json:"newUnreadId"`
	Rich          RichDetails             `json:"rich"`
	Owner         UserDetailsV2           `json:"owner"`
	Edited        bool                    `json:"edited"`
}

type CommunityPostRequest struct {
	Rich    RichPayload           `json:"rich"`
	Private *bool                 `json:"private,omitempty"`
	ReplyTo *CommunityPostReplyTo `json:"replyTo,omitempty"`
}

type CommunityPostReplyTo struct {
	Post           CommunityPostDescriptor `json:"post"`
	ContinueThread bool                    `json:"continueThread"`
}

type editCommunityPostRequest struct {
	Rich editCommunityPostRich `json:"rich"`
}

type editCommunityPostRich struct {
	Value RichPayload `json:"value"`
}

func (c *Client) ListCommunityPosts(ctx context.Context, auth *Authorization, cursorID *CursorID) (*Cursor[CommunityPostDetailsPlain], error) {
	path := "/community/list"
	if cursorID != nil {
		path += "/" + url.PathEscape(cursorID.Value())
	}

	var resp Cursor[CommunityPostDetailsPlain]

	err := c.do(ctx, auth, http.MethodGet, path, nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to list community posts: %w", err)
	}

	return &resp, nil
}

func (c *Client) CreateCommunityPost(ctx context.Context, auth *Authorization, request CommunityPostRequest) (*CommunityPostDetailsPlain, error) {
	if request.Rich.Entities == nil {
		request.Rich.Entities = map[RichEntityID]RichEntityPayload{}
	}

	var resp CommunityPostDetailsPlain

	err := c.do(ctx, auth, http.MethodPost, "/community", request, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to crete community post: %w", err)
	}

	return &resp, nil
}

func (c *Client) EditComunityPost(ctx context.Context, auth *Authorization, id CommunityPostID, rich RichPayload) (*CommunityPostDetailsPlain, error) {
	if rich.Entities == nil {
		rich.Entities = map[RichEntityID]RichEntityPayload{}
	}

	request := editCommunityPostRequest{
		Rich: editCommunityPostRich{
			Value: rich,
		},
	}

	path := fmt.Sprintf("/community/%d/edit", id.Value())

	var resp CommunityPostDetailsPlain
	err := c.do(ctx, auth, http.MethodPost, path, request, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to edit community post: %w", err)
	}

	return &resp, nil
}

func (c *Client) DeleteCommunityPost(ctx context.Context, auth *Authorization, id CommunityPostID) error {
	path := fmt.Sprintf("/community/%d/delete", id.Value())

	err := c.do(ctx, auth, http.MethodPost, path, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to delete community post: %w", err)
	}

	return nil
}

func (c *Client) MarkCommunityPostRead(ctx context.Context, auth *Authorization, post CommunityPostDescriptor) error {
	path := fmt.Sprintf("/community/%d/%s/read", post.ID.Value(), url.PathEscape(post.AccessHash.Value()))

	err := c.do(ctx, auth, http.MethodPost, path, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to mark post as read: %w", err)
	}

	return nil
}

func (c *Client) GetCommunityPostDetails(ctx context.Context, auth *Authorization, post CommunityPostDescriptor) (*CommunityPostDetailsResponse, error) {
	path := fmt.Sprintf("/community/2/%d/%s", post.ID.Value(), url.PathEscape(post.AccessHash.Value()))

	var resp CommunityPostDetailsResponse

	err := c.do(ctx, auth, http.MethodGet, path, nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to get community post details: %w", err)
	}

	return &resp, nil
}

func (c *Client) ListCommunityReplies(ctx context.Context, auth *Authorization, post CommunityPostDescriptor, cursorID *CursorID) (*Cursor[CommunityPostReply], error) {
	path := fmt.Sprintf("/community/%d/%s/replies2/", post.ID.Value(), url.PathEscape(post.AccessHash.Value()))

	if cursorID != nil {
		path += url.PathEscape(cursorID.Value())
	}

	var resp Cursor[CommunityPostReply]

	err := c.do(ctx, auth, http.MethodGet, path, nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to list community replies: %w", err)
	}

	return &resp, nil
}
