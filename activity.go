package sdk

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type activityDetailsResponse struct {
	Type              string               `json:"type"`
	ID                ActivityID           `json:"id"`
	Instant           time.Time            `json:"instant"`
	IsRead            bool                 `json:"isRead"`
	Post              CommunityPostDetails `json:"post"`
	CommonDenominator CommunityPostDetails `json:"commonDenominator"`
	From              UserDetails          `json:"from"`
	IsMutual          bool                 `json:"isMutual"`
}

type activityUnreadsResponse struct {
	Type       string     `json:"type"`
	ActivityID ActivityID `json:"activityId"`
}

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
func (c *Client) GetActivityUnreads(ctx context.Context, auth *Authorization) (ActivityUnreadsResponse, error) {
	var resp activityUnreadsResponse

	err := c.do(ctx, auth, http.MethodGet, "/activity/unreads/new", nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to get new activity unreads: %w", err)
	}

	switch resp.Type {
	case "some":
		return ActivityUnreadsResponseSome{
			ActivityID: resp.ActivityID,
		}, nil
	case "none":
		return ActivityUnreadsResponseNone{}, nil
	default:
		return nil, fmt.Errorf("unexpected activity unreads type: %s", resp.Type)
	}
}

// ListActivity returns paginated information about all user's activities.
func (c *Client) ListActivity(ctx context.Context, auth *Authorization, cursorID *CursorID) (Cursor[ActivityDetails], error) {
	var resp Cursor[activityDetailsResponse]

	err := c.do(ctx, auth, http.MethodGet, cursorPath("/activity/list", cursorID), nil, &resp)
	if err != nil {
		return Cursor[ActivityDetails]{}, fmt.Errorf("failed to list activity: %w", err)
	}

	result := Cursor[ActivityDetails]{
		Data:   make([]ActivityDetails, 0, len(resp.Data)),
		NextID: resp.NextID,
	}

	for _, activity := range resp.Data {
		common := activityDetailsCommon{
			ID:      activity.ID,
			Instant: activity.Instant,
			IsRead:  activity.IsRead,
		}

		switch activity.Type {
		case "new_reply":
			result.Data = append(result.Data, ActivityDetailsNewReply{
				activityDetailsCommon: common,
				Post:                  activity.Post,
			})
		case "indirect_replies":
			result.Data = append(result.Data, ActivityDetailsIndirectReplies{
				activityDetailsCommon: common,
				Post:                  activity.Post,
				CommonDenominator:     activity.CommonDenominator,
			})
		case "new_request":
			result.Data = append(result.Data, ActivityDetailsNewRequest{
				activityDetailsCommon: common,
				From:                  activity.From,
				IsMutual:              activity.IsMutual,
			})
		case "mention":
			result.Data = append(result.Data, ActivityDetailsMention{
				activityDetailsCommon: common,
				Post:                  activity.Post,
			})
		default:
			return Cursor[ActivityDetails]{}, fmt.Errorf("unexpected activity type: %s", activity.Type)
		}
	}

	return result, nil
}
