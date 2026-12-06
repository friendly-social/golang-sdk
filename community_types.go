package sdk

import "encoding/json"

type CommunityPostID struct {
	value int64
}

func NewCommunityPostID(value int64) CommunityPostID {
	return CommunityPostID{value: value}
}

func (id CommunityPostID) Value() int64 {
	return id.value
}

func (id CommunityPostID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.value)
}

func (id *CommunityPostID) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &id.value)
}

type CommunityPostAccessHash struct {
	value string
}

func NewCommunityPostAccessHash(value string) CommunityPostAccessHash {
	return CommunityPostAccessHash{value: value}
}

func (id CommunityPostAccessHash) Value() string {
	return id.value
}

func (id CommunityPostAccessHash) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.value)
}

func (id *CommunityPostAccessHash) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &id.value)
}
