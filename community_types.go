package sdk

import (
	"encoding/json"
	"fmt"
	"time"
)

var (
	ErrCommunityPostAccessHashLengthMustBe256 = fmt.Errorf("community post access hash must be 256 characters long")
)

// --- COMMUNITY POST DETAILS ---

// CommunityPostDetails is a sealed structure that represents details about some post.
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

// CommunityPostDetailsDeleted represents deleted post (e.g. person wrote a reply, someone replied on it, but you still need to show the conversation tree).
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

// CommunityPostAccessHash represents the unique hash associated with post.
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
