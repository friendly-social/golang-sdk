package sdk

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// --- RICH PAYLOAD ---

// RichPayload represents payload for the rich text with all the entities in it.
type RichPayload struct {
	Markdown string
	Entities map[RichEntityID]RichEntityPayload
}

type richPayload struct {
	Markdown string                             `json:"markdown"`
	Entities map[RichEntityID]richEntityPayload `json:"entities"`
}

func (p RichPayload) raw() richPayload {
	entities := make(map[RichEntityID]richEntityPayload, len(p.Entities))
	for k, v := range p.Entities {
		entities[k] = v.raw()
	}

	return richPayload{
		Markdown: p.Markdown,
		Entities: entities,
	}
}

// --- RICH ENTITY PAYLOAD ---

// RichEntityPayload is a sealed structure that represents payload for the rich text.
type RichEntityPayload interface {
	raw() richEntityPayload
	richEntityPayload()
}

// RichEntityPayloadMention represents payload for the rich text with mention of another user.
type RichEntityPayloadMention struct {
	UserID UserID
}

type richEntityPayload struct {
	Type   string `json:"type"`
	UserID UserID `json:"userId"`
}

func (p RichEntityPayloadMention) richEntityPayload() {}

func (p RichEntityPayloadMention) raw() richEntityPayload {
	return richEntityPayload{
		Type:   "mention",
		UserID: p.UserID,
	}
}

// --- RICH DETAILS ---

// RichDetails represents rich text with all the entities in it.
type RichDetails struct {
	Markdown string
	Entities map[RichEntityID]RichEntityDetails
}

type richDetails struct {
	Markdown string                             `json:"markdown"`
	Entities map[RichEntityID]richEntityDetails `json:"entities"`
}

func (d richDetails) typed() RichDetails {
	entities := make(map[RichEntityID]RichEntityDetails, len(d.Entities))
	for k, v := range d.Entities {
		entities[k] = v.typed()
	}

	return RichDetails{
		Markdown: d.Markdown,
		Entities: entities,
	}
}

// --- RICH ENTITY DETAILS ---

// RichEntityDetails is a sealed structure that represents entity in rich text.
type RichEntityDetails interface {
	richEntityDetails()
}

// RichEntityDetailsMention represents mention entity.
type RichEntityDetailsMention struct {
	User UserDetails
}

func (d RichEntityDetailsMention) richEntityDetails() {}

// RichEntityDetailsUnknown represents unknown (possibly currently unsupported) entity.
type RichEntityDetailsUnknown struct{}

func (d RichEntityDetailsUnknown) richEntityDetails() {}

type richEntityDetails struct {
	Type string      `json:"type"`
	User UserDetails `json:"user"`
}

func (d richEntityDetails) typed() RichEntityDetails {
	switch d.Type {
	case "mention":
		return RichEntityDetailsMention{
			User: d.User,
		}
	default:
		return RichEntityDetailsUnknown{}
	}
}

// --- RICH ENTITY ID ---

// RichEntityID represents the unique identifier of the rich text entity.
type RichEntityID struct {
	value int64
}

// Value returns RichEntityID as a plain int64.
func (i RichEntityID) Value() int64 {
	return i.value
}

// NewRichEntityID creates new RichEntityID from int64.
func NewRichEntityID(i int64) RichEntityID {
	return RichEntityID{value: i}
}

func (i RichEntityID) MarshalJSON() ([]byte, error) {
	return json.Marshal(i.value)
}

func (i *RichEntityID) UnmarshalJSON(bytes []byte) error {
	return json.Unmarshal(bytes, &i.value)
}

func (i RichEntityID) MarshalText() ([]byte, error) {
	return strconv.AppendInt(nil, i.value, 10), nil
}

func (i *RichEntityID) UnmarshalText(text []byte) error {
	value, err := strconv.ParseInt(string(text), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid RichEntityID with value '%q': %w", text, err)
	}

	i.value = value
	return nil
}
