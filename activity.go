package sdk

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const (
	ActivityTypeNewReply        = "new_reply"
	ActivityTypeIndirectReplies = "indirect_replies"
	ActivityTypeNewRequest      = "new_request"
	ActivityTypeMantion         = "mention"
)

type ActivityDetails struct {
	Type              string                `json:"type"`
	ID                ActivityID            `json:"id"`
	Instant           time.Time             `json:"instant"`
	IsRead            bool                  `json:"isRead"`
	Post              *CommunityPostDetails `json:"post,omitempty"`
	CommonDenominator *CommunityPostDetails `json:"commonDenominator,omitempty"`
	From              *UserDetailsV2        `json:"from,omitempty"`
	IsMutual          *bool                 `json:"isMutual,omitempty"`
}

type ActivityUnreads struct {
	Type       string      `json:"type"`
	ActivityID *ActivityID `json:"activityId,omitempty"`
}

func (c *Client) AcknowledgeActivityUnreads(ctx context.Context, auth *Authorization) error {
	err := c.do(ctx, auth, http.MethodPost, "/activity/unreads/acknowledge", nil, nil)
	if err != nil {
		return fmt.Errorf("failed to acknowledge activity unreads: %w", err)
	}

	return nil
}

func (c *Client) MarkActivityRead(ctx context.Context, auth *Authorization, id ActivityID) error {
	path := fmt.Sprintf("/activity/read/%d", id.Value())

	err := c.do(ctx, auth, http.MethodPost, path, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to mark activity as read: %w", err)
	}

	return nil
}

func (c *Client) MarkAllActivityRead(ctx context.Context, auth *Authorization) error {
	err := c.do(ctx, auth, http.MethodPost, "/activity/read/all", nil, nil)
	if err != nil {
		return fmt.Errorf("failed to mark activity as read: %w", err)
	}

	return nil
}

func (c *Client) GetNewActivityUnreads(ctx context.Context, auth *Authorization) (*ActivityUnreads, error) {
	var resp ActivityUnreads

	err := c.do(ctx, auth, http.MethodGet, "/activity/unreads/new", nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to get new activity unreads: %w", err)
	}

	switch resp.Type {
	case "none":
		if resp.ActivityID != nil {
			return nil, fmt.Errorf("invalid activity unreads response: unexpected activityID")
		}
	case "some":
		{
			if resp.ActivityID == nil {
				return nil, fmt.Errorf("invalid activity unreads response: missing activityID")
			}
		}
	default:
		return nil, fmt.Errorf("unexpected activity unread type: %q", resp.Type)
	}

	return &resp, nil
}

func (c *Client) ListActivity(ctx context.Context, auth *Authorization, cursorID *CursorID) (*Cursor[ActivityDetails], error) {
	path := "/activity/list"
	if cursorID != nil {
		path += "/" + url.PathEscape(cursorID.Value())
	}

	var resp Cursor[ActivityDetails]

	err := c.do(ctx, auth, http.MethodGet, path, nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to list activity: %w", err)
	}

	return &resp, nil
}


