package sdk

import (
	"encoding/json"
	"fmt"
)

var (
	ErrFileAccessHashLengthMustBe256 = fmt.Errorf("file access hash must be 256 characters length")
)

// --- ID ---

// FileID represents the unique identifier of any file.
type FileID struct {
	value int64
}

// Value returns FileID as a plain int64.
func (i FileID) Value() int64 {
	return i.value
}

// NewFileID creates new FileID from int64.
func NewFileID(i int64) FileID {
	return FileID{value: i}
}

func (i FileID) MarshalJSON() ([]byte, error) {
	return json.Marshal(i.value)
}

func (i *FileID) UnmarshalJSON(bytes []byte) error {
	return json.Unmarshal(bytes, &i.value)
}

// --- HASH ---

// FileAccessHash represents the unique hash associated with file. Works in pair with FileID.
type FileAccessHash struct {
	value string
}

// Value returns FileAccessHash as a plain string.
func (h FileAccessHash) Value() string {
	return h.value
}

// NewFileAccessHash creates new FileAccessHash or returns an error if hash length isn't 256.
func NewFileAccessHash(s string) (FileAccessHash, error) {
	if len(s) != 256 {
		return FileAccessHash{}, fmt.Errorf("length is %d: %w", len(s), ErrFileAccessHashLengthMustBe256)
	}

	return FileAccessHash{value: s}, nil
}

func (h FileAccessHash) MarshalJSON() ([]byte, error) {
	return json.Marshal(h.value)
}

func (h *FileAccessHash) UnmarshalJSON(bytes []byte) error {
	return json.Unmarshal(bytes, &h.value)
}
