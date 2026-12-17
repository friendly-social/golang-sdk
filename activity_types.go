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

// --- ACTIVITY UNREADS RESPONSE ---

// ActivityUnreadsResponse is a sealed structure that represents details about unread activities on user's account.
type ActivityUnreadsResponse interface {
	activityUnreadsResponse()
}

// ActivityUnreadsResponseSome means that some unread activities exist and contains ID of oldest of them.
type ActivityUnreadsResponseSome struct {
	ActivityID ActivityID
}

func (ActivityUnreadsResponseSome) activityUnreadsResponse() {}

// ActivityUnreadsResponseNone means that no unread activities exist.
type ActivityUnreadsResponseNone struct{}

func (ActivityUnreadsResponseNone) activityUnreadsResponse() {}

// --- ACTIVITY ID ---

// ActivityId identifies an activity event.
type ActivityID struct {
	value int64
}

// NewActivityID creates an activity event identifier.
func NewActivityID(value int64) ActivityID {
	return ActivityID{value: value}
}

// Value returns ActivityID as a plain value.
func (id ActivityID) Value() int64 {
	return id.value
}

func (id ActivityID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.value)
}

func (id *ActivityID) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &id.value)
}
