package sdk

import (
	"context"
	"fmt"
	"net/http"
)

// AcknowledgeActivityUnreads acknowledges the existence of new unread activities so the client can fetch them on the next call of GetActivityUnreads.
func (c *Client) AcknowledgeActivityUnreads(ctx context.Context, auth *Authorization) error {
	err := c.do(ctx, auth, http.MethodPost, "/activity/unreads/acknowledge", nil, nil)
	if err != nil {
		return fmt.Errorf("failed to acknowledge activity unreads: %w", err)
	}

	return nil
}

// MarkActivityRead marks activity with provided ActivityID as read.
func (c *Client) MarkActivityRead(ctx context.Context, auth *Authorization, id ActivityID) error {
	path := fmt.Sprintf("/activity/read/%d", id.Value())

	err := c.do(ctx, auth, http.MethodPost, path, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to mark activity as read: %w", err)
	}

	return nil
}

// MarkAllActivityRead marks all activity of Authorization as read.
func (c *Client) MarkAllActivityRead(ctx context.Context, auth *Authorization) error {
	err := c.do(ctx, auth, http.MethodPost, "/activity/read/all", nil, nil)
	if err != nil {
		return fmt.Errorf("failed to mark all activity as read: %w", err)
	}

	return nil
}

// GetActivityUnreads returns information about unread activities.
func (c *Client) GetActivityUnreads(ctx context.Context, auth *Authorization) (ActivityUnreads, error) {
	var unreads activityUnreads

	err := c.do(ctx, auth, http.MethodGet, "/activity/unreads/new", nil, &unreads)
	if err != nil {
		return nil, fmt.Errorf("failed to get new activity unreads: %w", err)
	}

	return unreads.typed(), nil
}

// ListActivity returns paginated information about all user's activities.
func (c *Client) ListActivity(ctx context.Context, auth *Authorization, cursorID *CursorID) (Cursor[ActivityDetails], error) {
	var resp Cursor[activityDetails]

	err := c.do(ctx, auth, http.MethodGet, cursorPath("/activity/list", cursorID), nil, &resp)
	if err != nil {
		return Cursor[ActivityDetails]{}, fmt.Errorf("failed to list activity: %w", err)
	}

	result := Cursor[ActivityDetails]{
		Data:   make([]ActivityDetails, 0, len(resp.Data)),
		NextID: resp.NextID,
	}

	for _, activity := range resp.Data {
		result.Data = append(result.Data, activity.typed())
	}

	return result, nil
}
