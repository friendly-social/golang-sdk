package sdk

import (
	"encoding/json"
	"fmt"
)

// Cursor represents paginated data, with the Cursor to the next bunch of it, which is nil if there is no more of it.
type Cursor[T any] struct {
	Data   []T       `json:"data"`
	NextID *CursorID `json:"nextId"`
}

// CursorID represents a pointer to some bunch of paginated data.
type CursorID struct {
	value string
}

// Value returns CursorID as a plain string.
func (i CursorID) Value() string {
	return i.value
}

func cursorPath(path string, cursorId *CursorID) string {
	if cursorId == nil {
		return path
	}

	return fmt.Sprintf("%s/%s", path, cursorId.Value())
}

func (i CursorID) MarshalJSON() ([]byte, error) {
	return json.Marshal(i.value)
}

func (i *CursorID) UnmarshalJSON(bytes []byte) error {
	return json.Unmarshal(bytes, &i.value)
}
