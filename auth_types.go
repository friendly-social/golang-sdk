package sdk

import (
	"encoding/json"
	"fmt"
)

var (
	ErrTokenLengthMustBe256          = fmt.Errorf("token must be 256 characters long")
	ErrUserAccessHashLengthMustBe256 = fmt.Errorf("user access hash must be 256 characters long")
)

// --- USER ID ---

// UserID represents the unique identifier of user.
type UserID struct {
	value int64
}

// NewUserID creates new UserID from int64.
func NewUserID(i int64) UserID {
	return UserID{value: i}
}

// Value returns UserID as a plain int64.
func (i UserID) Value() int64 {
	return i.value
}

func (i UserID) MarshalJSON() ([]byte, error) {
	return json.Marshal(i.value)
}

func (i *UserID) UnmarshalJSON(bytes []byte) error {
	return json.Unmarshal(bytes, &i.value)
}

// --- ACCESS HASH ---

// UserAccessHash represents the unique hash associated with user. Works in trio with UserID and Token.
type UserAccessHash struct {
	value string
}

// Value returns UserAccessHash as a plain string.
func (h UserAccessHash) Value() string {
	return h.value
}

// NewUserAccessHash creates new UserAccessHash or returns an error if hash length isn't 256.
func NewUserAccessHash(s string) (UserAccessHash, error) {
	if len(s) != 256 {
		return UserAccessHash{}, fmt.Errorf("length is %d: %w", len(s), ErrUserAccessHashLengthMustBe256)
	}

	return UserAccessHash{value: s}, nil
}

func (h UserAccessHash) MarshalJSON() ([]byte, error) {
	return json.Marshal(h.value)
}

func (h *UserAccessHash) UnmarshalJSON(bytes []byte) error {
	return json.Unmarshal(bytes, &h.value)
}

// --- TOKEN ---

// Token represents access token for the user. Works in trio with UserID and UserAccessHash.
type Token struct {
	value string
}

// Value returns Token as a plain string.
func (t Token) Value() string {
	return t.value
}

// NewToken creates new Token or returns an error if token's length isn't 256.
func NewToken(s string) (Token, error) {
	if len(s) != 256 {
		return Token{}, fmt.Errorf("length is %d: %w", len(s), ErrTokenLengthMustBe256)
	}

	return Token{value: s}, nil
}

func (t Token) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.value)
}

func (t *Token) UnmarshalJSON(bytes []byte) error {
	return json.Unmarshal(bytes, &t.value)
}
