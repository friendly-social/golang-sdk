package sdk

type RichEntityID int64

const RichEntityTypeMention = "mention"

type RichPayload struct {
	Markdown string                             `json:"markdown"`
	Entities map[RichEntityID]RichEntityPayload `json:"entities"`
}

type RichEntityPayload struct {
	Type   string `json:"type"`
	UserID UserID `json:"userId"`
}

type RichDetails struct {
	Markdown string                             `json:"markdown"`
	Entities map[RichEntityID]RichEntityDetails `json:"entities"`
}

type RichEntityDetails struct {
	Type string         `json:"type"`
	User *UserDetailsV2 `json:"user,omitempty"`
}
