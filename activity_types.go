package sdk

import "encoding/json"

// ActivityId identifies an activity event.
type ActivityID struct {
	value int64
}

// NewActivityID creates an activity event identifier.
func NewActivityID(value int64) ActivityID {
	return ActivityID{value: value}
}

func (id ActivityID) Value() int64 {
	return id.value
}

func (id ActivityID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.value)
}

func (id *ActivityID) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &id.value)
}
