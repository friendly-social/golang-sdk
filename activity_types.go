package sdk

import (
	"encoding/json"
	"time"
)

// --- ACTIVITY DETAILS ---

// ActivityDetails is a sealed structure that represents details about some activity on the user's account.
type ActivityDetails interface {
	GetID() ActivityID
	GetInstant() time.Time
	GetIsRead() bool

	activityDetails()
}

type activityDetailsCommon struct {
	ID      ActivityID
	Instant time.Time
	IsRead  bool
}

func (d activityDetailsCommon) GetID() ActivityID     { return d.ID }
func (d activityDetailsCommon) GetInstant() time.Time { return d.Instant }
func (d activityDetailsCommon) GetIsRead() bool       { return d.IsRead }
func (activityDetailsCommon) activityDetails()        {}

// ActivityDetailsNewReply represents activity on which someone replies under user's (re)post or reply.
type ActivityDetailsNewReply struct {
	activityDetailsCommon
	Post CommunityPostDetails
}

// ActivityDetailsIndirectReplies represents activity on which someone replies to reply neighboring to user's one.
type ActivityDetailsIndirectReplies struct {
	activityDetailsCommon
	Post              CommunityPostDetails
	CommonDenominator CommunityPostDetails
}

// ActivityDetailsNewRequest represents activity on which someone sends a friend request to user.
// When IsMutual is true, the activity represents that user's friend request was accepted.
type ActivityDetailsNewRequest struct {
	activityDetailsCommon
	From     UserDetails
	IsMutual bool
}

// ActivityDetailsMention represents activity on which someone mentions user in their post or reply.
type ActivityDetailsMention struct {
	activityDetailsCommon
	Post CommunityPostDetails
}

// ActivityDetailsUnknown represents unknown (possibly currently unsupported) activity.
type ActivityDetailsUnknown struct {
	activityDetailsCommon
}

type activityDetails struct {
	Type              string               `json:"type"`
	ID                ActivityID           `json:"id"`
	Instant           time.Time            `json:"instant"`
	IsRead            bool                 `json:"isRead"`
	Post              communityPostDetails `json:"post"`
	CommonDenominator communityPostDetails `json:"commonDenominator"`
	From              UserDetails          `json:"from"`
	IsMutual          bool                 `json:"isMutual"`
}

func (d activityDetails) typed() ActivityDetails {
	common := activityDetailsCommon{
		ID:      d.ID,
		Instant: d.Instant,
		IsRead:  d.IsRead,
	}

	switch d.Type {
	case "new_reply":
		return ActivityDetailsNewReply{
			activityDetailsCommon: common,
			Post:                  d.Post.typed(),
		}
	case "indirect_replies":
		return ActivityDetailsIndirectReplies{
			activityDetailsCommon: common,
			Post:                  d.Post.typed(),
			CommonDenominator:     d.CommonDenominator.typed(),
		}
	case "new_request":
		return ActivityDetailsNewRequest{
			activityDetailsCommon: common,
			From:                  d.From,
			IsMutual:              d.IsMutual,
		}
	case "mention":
		return ActivityDetailsMention{
			activityDetailsCommon: common,
			Post:                  d.Post.typed(),
		}
	default:
		return ActivityDetailsUnknown{activityDetailsCommon: common}
	}
}

// --- ACTIVITY UNREADS RESPONSE ---

// ActivityUnreads is a sealed structure that represents details about unread activities on user's account.
type ActivityUnreads interface {
	activityUnreads()
}

// ActivityUnreadsSome means that some unread activities exist and contains ID of oldest of them.
type ActivityUnreadsSome struct {
	ActivityID ActivityID
}

func (ActivityUnreadsSome) activityUnreads() {}

// ActivityUnreadsNone means that no unread activities exist.
type ActivityUnreadsNone struct{}

func (ActivityUnreadsNone) activityUnreads() {}

// ActivityUnreadsUnknown represents unknown (possibly currently unsupported) activity unreads status.
type ActivityUnreadsUnknown struct{}

func (ActivityUnreadsUnknown) activityUnreads() {}

type activityUnreads struct {
	Type       string     `json:"type"`
	ActivityID ActivityID `json:"activityId"`
}

func (u activityUnreads) typed() ActivityUnreads {
	switch u.Type {
	case "some":
		return ActivityUnreadsSome{
			ActivityID: u.ActivityID,
		}
	case "none":
		return ActivityUnreadsNone{}
	default:
		return ActivityUnreadsUnknown{}
	}
}

// --- ACTIVITY ID ---

// ActivityId represents the unique identifier of activity event.
type ActivityID struct {
	value int64
}

// Value returns ActivityID as a plain int64.
func (id ActivityID) Value() int64 {
	return id.value
}

// NewActivityID creates new ActivityID from int64.
func NewActivityID(value int64) ActivityID {
	return ActivityID{value: value}
}

func (id ActivityID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.value)
}

func (id *ActivityID) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &id.value)
}
