package sdk

import (
	"context"
	"fmt"
	"net/http"
)

// CommunityPostReplyTo represents a post to which you want to reply.
type CommunityPostReplyTo struct {
	ContinueThread bool                    `json:"continueThread"`
	Post           CommunityPostDescriptor `json:"post"`
}

// CommunityPostDescriptor is a helper structure for composing post's ID and AccessHash.
type CommunityPostDescriptor struct {
	ID         CommunityPostID         `json:"id"`
	AccessHash CommunityPostAccessHash `json:"accessHash"`
}

type editCommunityPostRequest struct {
	Rich editCommunityPostRich `json:"rich"`
}

type editCommunityPostRich struct {
	Value RichPayload `json:"value"`
}

// ListCommunityPosts returns paginated posts from the community page.
func (c *Client) ListCommunityPosts(ctx context.Context, auth *Authorization, cursorID *CursorID) (Cursor[CommunityPostDetailsPlain], error) {
	var resp Cursor[communityPostDetails]
	err := c.do(ctx, auth, http.MethodGet, cursorPath("/community/list", cursorID), nil, &resp)
	if err != nil {
		return Cursor[CommunityPostDetailsPlain]{}, fmt.Errorf("failed to list community posts: %w", err)
	}

	result := Cursor[CommunityPostDetailsPlain]{
		Data:   make([]CommunityPostDetailsPlain, 0, len(resp.Data)),
		NextID: resp.NextID,
	}

	for _, post := range resp.Data {
		if plain, ok := post.typed().(CommunityPostDetailsPlain); ok {
			result.Data = append(result.Data, plain)
		}
	}

	return result, nil
}

// CreateCommunityPost creates some post (or reply) using provided CommunityPostPayload.
func (c *Client) CreateCommunityPost(ctx context.Context, auth *Authorization, payload CommunityPostPayload) (CommunityPostDetailsPlain, error) {
	if payload.Rich.Entities == nil {
		payload.Rich.Entities = map[RichEntityID]RichEntityPayload{}
	}

	var resp communityPostDetails
	err := c.do(ctx, auth, http.MethodPost, "/community", payload, &resp)
	if err != nil {
		return CommunityPostDetailsPlain{}, fmt.Errorf("failed to create community post: %w", err)
	}

	if plain, ok := resp.typed().(CommunityPostDetailsPlain); ok {
		return plain, nil
	}

	return CommunityPostDetailsPlain{}, fmt.Errorf("returned post with id %d is not plain", resp.typed().GetID().Value())
}

// EditCommunityPost edits the post's with provided CommunityPostID rich text with provided RichPayload.
func (c *Client) EditCommunityPost(ctx context.Context, auth *Authorization, id CommunityPostID, rich RichPayload) (CommunityPostDetailsPlain, error) {
	if rich.Entities == nil {
		rich.Entities = map[RichEntityID]RichEntityPayload{}
	}

	request := editCommunityPostRequest{
		Rich: editCommunityPostRich{
			Value: rich,
		},
	}

	var resp communityPostDetails
	err := c.do(ctx, auth, http.MethodPost, path("/community/%d/edit", id.Value()), request, &resp)
	if err != nil {
		return CommunityPostDetailsPlain{}, fmt.Errorf("failed to edit community post: %w", err)
	}

	if plain, ok := resp.typed().(CommunityPostDetailsPlain); ok {
		return plain, nil
	}

	return CommunityPostDetailsPlain{}, fmt.Errorf("returned post with id %d is not plain", resp.typed().GetID().Value())
}

// DeleteCommunityPost deletes the post.
func (c *Client) DeleteCommunityPost(ctx context.Context, auth *Authorization, id CommunityPostID) error {
	err := c.do(ctx, auth, http.MethodPost, path("/community/%d/delete", id.Value()), nil, nil)
	if err != nil {
		return fmt.Errorf("failed to delete community post: %w", err)
	}

	return nil
}

// MarkCommunityPostRead marks the post as read.
func (c *Client) MarkCommunityPostRead(ctx context.Context, auth *Authorization, post CommunityPostDescriptor) error {
	path := path("/community/%d/%s/read", post.ID.Value(), post.AccessHash.Value())

	err := c.do(ctx, auth, http.MethodPost, path, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to mark post as read: %w", err)
	}

	return nil
}

// GetCommunityPostDetails returns the complete information about the post.
func (c *Client) GetCommunityPostDetails(ctx context.Context, auth *Authorization, post CommunityPostDescriptor) (CommunityPostDetailsResponse, error) {
	path := path("/community/2/%d/%s", post.ID.Value(), post.AccessHash.Value())
	var resp communityPostDetailsResponse

	err := c.do(ctx, auth, http.MethodGet, path, nil, &resp)
	if err != nil {
		return CommunityPostDetailsResponse{}, fmt.Errorf("failed to get community post details: %w", err)
	}

	return resp.typed(), nil
}

// ListCommunityReplies returns replies for some post.
func (c *Client) ListCommunityReplies(ctx context.Context, auth *Authorization, post CommunityPostDescriptor, cursorID *CursorID) (Cursor[CommunityPostReply], error) {
	path := cursorPath(path("/community/%d/%s/replies2/", post.ID.Value(), post.AccessHash.Value()), cursorID)
	var resp Cursor[communityPostReply]

	err := c.do(ctx, auth, http.MethodGet, path, nil, &resp)
	if err != nil {
		return Cursor[CommunityPostReply]{}, fmt.Errorf("failed to list community replies: %w", err)
	}

	result := Cursor[CommunityPostReply]{
		Data:   make([]CommunityPostReply, 0, len(resp.Data)),
		NextID: resp.NextID,
	}

	for _, reply := range resp.Data {
		result.Data = append(result.Data, reply.typed())
	}

	return result, nil
}
