package sdk

import (
	"encoding/json"
	"fmt"
	"time"
)

var (
	ErrCommunityPostAccessHashLengthMustBe256 = fmt.Errorf("community post access hash must be 256 characters long")
)

// --- COMMUNITY POST DETAILS RESPONSE ---

// CommunityPostDetailsResponse represents all information about the post.
type CommunityPostDetailsResponse struct {
	Post     CommunityPostDetails
	Replies  Cursor[CommunityPostReply]
	Upstream []CommunityPostDetails
}

type communityPostDetailsResponse struct {
	Post     communityPostDetails       `json:"post"`
	Replies  Cursor[communityPostReply] `json:"replies"`
	Upstream []communityPostDetails     `json:"upstream"`
}

func (r communityPostDetailsResponse) typed() CommunityPostDetailsResponse {
	upstream := make([]CommunityPostDetails, 0, len(r.Upstream))
	for _, post := range r.Upstream {
		upstream = append(upstream, post.typed())
	}

	replies := Cursor[CommunityPostReply]{
		Data:   make([]CommunityPostReply, 0, len(r.Replies.Data)),
		NextID: r.Replies.NextID,
	}

	for _, reply := range r.Replies.Data {
		replies.Data = append(replies.Data, reply.typed())
	}

	return CommunityPostDetailsResponse{
		Post:     r.Post.typed(),
		Replies:  replies,
		Upstream: upstream,
	}
}

// --- COMMUNITY POST DETAILS ---

// CommunityPostDetails is a sealed structure that represents details about the post.
type CommunityPostDetails interface {
	GetID() CommunityPostID
	GetAccessHash() CommunityPostAccessHash
	GetInstant() time.Time
	GetPrivate() bool
	GetReplyPreviews() []UserDetails
	GetNewUnreadID() *CommunityPostID

	communityPostDetails()
}

type communityPostDetailsCommon struct {
	ID            CommunityPostID
	AccessHash    CommunityPostAccessHash
	Instant       time.Time
	Private       bool
	ReplyPreviews []UserDetails
	NewUnreadID   *CommunityPostID
}

func (c communityPostDetailsCommon) GetID() CommunityPostID                 { return c.ID }
func (c communityPostDetailsCommon) GetAccessHash() CommunityPostAccessHash { return c.AccessHash }
func (c communityPostDetailsCommon) GetInstant() time.Time                  { return c.Instant }
func (c communityPostDetailsCommon) GetPrivate() bool                       { return c.Private }
func (c communityPostDetailsCommon) GetReplyPreviews() []UserDetails        { return c.ReplyPreviews }
func (c communityPostDetailsCommon) GetNewUnreadID() *CommunityPostID       { return c.NewUnreadID }
func (communityPostDetailsCommon) communityPostDetails()                    {}

// CommunityPostDetailsDeleted represents deleted post (e.g. a person wrote the reply, someone replied on it, and the person deleted their post,
// but you still need to show the conversation tree).
type CommunityPostDetailsDeleted struct {
	communityPostDetailsCommon
}

// CommunityPostDetailsPlain represents average post.
type CommunityPostDetailsPlain struct {
	communityPostDetailsCommon
	SharedBy []UserDetails
	Rich     RichDetails
	Owner    UserDetails
	Edited   bool
}

// CommunityPostDetailsUnknown represents unknown (possibly currently unsupported) post.
type CommunityPostDetailsUnknown struct {
	communityPostDetailsCommon
}

type communityPostDetails struct {
	Type          string                  `json:"type"`
	ID            CommunityPostID         `json:"id"`
	AccessHash    CommunityPostAccessHash `json:"accessHash"`
	Instant       time.Time               `json:"instant"`
	Private       bool                    `json:"private"`
	ReplyPreviews []UserDetails           `json:"replyPreviews"`
	NewUnreadID   *CommunityPostID        `json:"newUnreadId"`

	SharedBy []UserDetails `json:"sharedBy"`
	Rich     richDetails   `json:"rich"`
	Owner    UserDetails   `json:"owner"`
	Edited   bool          `json:"edited"`
}

func (d communityPostDetails) typed() CommunityPostDetails {
	common := communityPostDetailsCommon{
		ID:            d.ID,
		AccessHash:    d.AccessHash,
		Instant:       d.Instant,
		Private:       d.Private,
		ReplyPreviews: d.ReplyPreviews,
		NewUnreadID:   d.NewUnreadID,
	}

	switch d.Type {
	case "plain":
		return CommunityPostDetailsPlain{
			communityPostDetailsCommon: common,
			SharedBy:                   d.SharedBy,
			Rich:                       d.Rich.typed(),
			Owner:                      d.Owner,
			Edited:                     d.Edited,
		}
	case "deleted":
		return CommunityPostDetailsDeleted{communityPostDetailsCommon: common}
	default:
		return CommunityPostDetailsUnknown{communityPostDetailsCommon: common}
	}
}

// --- COMMUNITY POST REPLY ---

// CommunityPostReply is a sealed structure that represents reply on the post.
type CommunityPostReply interface {
	communityPostReply()
}

// CommunityPostReplySingle represents reply as a single post.
type CommunityPostReplySingle struct {
	Post CommunityPostDetails
}

func (r CommunityPostReplySingle) communityPostReply() {}

// CommunityPostReplyThread represents reply as a thread of posts.
type CommunityPostReplyThread struct {
	Thread []CommunityPostDetails
}

func (r CommunityPostReplyThread) communityPostReply() {}

// CommunityPostReplyUnknown represents unknown (possibly currently unsupported) post reply.
type CommunityPostReplyUnknown struct{}

func (r CommunityPostReplyUnknown) communityPostReply() {}

type communityPostReply struct {
	Type   string                 `json:"type"`
	Post   communityPostDetails   `json:"post"`
	Thread []communityPostDetails `json:"thread"`
}

func (r communityPostReply) typed() CommunityPostReply {
	switch r.Type {
	case "single":
		return CommunityPostReplySingle{
			Post: r.Post.typed(),
		}
	case "thread":
		thread := make([]CommunityPostDetails, 0, len(r.Thread))
		for _, post := range r.Thread {
			thread = append(thread, post.typed())
		}

		return CommunityPostReplyThread{
			Thread: thread,
		}
	default:
		return CommunityPostReplyUnknown{}
	}
}

// COMMUNITY POST PAYLOAD

// CommunityPostPayload represents the information you need to pass to the server to create a post.
type CommunityPostPayload struct {
	Private bool
	Rich    RichPayload
	ReplyTo *CommunityPostReplyTo
}

type communityPostPayload struct {
	Private bool                  `json:"private"`
	Rich    richPayload           `json:"rich"`
	ReplyTo *CommunityPostReplyTo `json:"replyTo"`
}

func (p CommunityPostPayload) raw() communityPostPayload {
	return communityPostPayload{
		Private: p.Private,
		Rich:    p.Rich.raw(),
		ReplyTo: p.ReplyTo,
	}
}

// --- COMMUNITY POST ID ---

// CommunityPostID represents the unique identifier of post.
type CommunityPostID struct {
	value int64
}

// Value returns CommunityPostID as a plain int64.
func (id CommunityPostID) Value() int64 {
	return id.value
}

// NewCommunityPostID creates new CommunityPostID from int64.
func NewCommunityPostID(value int64) CommunityPostID {
	return CommunityPostID{value: value}
}

func (id CommunityPostID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.value)
}

func (id *CommunityPostID) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &id.value)
}

// --- COMMUNITY POST ACCESS HASH ---

// CommunityPostAccessHash represents the unique access hash associated with post.
type CommunityPostAccessHash struct {
	value string
}

// Value returns CommunityPostAccessHash as a plain string.
func (id CommunityPostAccessHash) Value() string {
	return id.value
}

// NewCommunityPostAccessHash creates new CommunityPostAccessHash or returns an error if hash length isn't 256.
func NewCommunityPostAccessHash(s string) (CommunityPostAccessHash, error) {
	if len(s) != 256 {
		return CommunityPostAccessHash{}, fmt.Errorf("length is %d: %w", len(s), ErrCommunityPostAccessHashLengthMustBe256)
	}

	return CommunityPostAccessHash{value: s}, nil
}

func (id CommunityPostAccessHash) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.value)
}

func (id *CommunityPostAccessHash) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &id.value)
}
