package sdk

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRichTypes(t *testing.T) {
	t.Run("RichEntityID", func(t *testing.T) {
		id := NewRichEntityID(123)
		require.Equal(t, RichEntityID{value: 123}, id)
		require.Equal(t, int64(123), id.Value())

		data, err := json.Marshal(id)
		require.NoError(t, err)
		require.Equal(t, `123`, string(data))

		var loadedID RichEntityID
		err = json.Unmarshal(data, &loadedID)
		require.NoError(t, err)
		require.Equal(t, id, loadedID)
	})
}

func TestRichPayloadRaw(t *testing.T) {
	typed := RichPayload{
		Markdown: "something",
		Entities: map[RichEntityID]RichEntityPayload{
			NewRichEntityID(1): RichEntityPayloadMention{
				UserID: NewUserID(42),
			},
		},
	}

	raw := typed.raw()
	require.Equal(t, richPayload{
		Markdown: "something",
		Entities: map[RichEntityID]richEntityPayload{
			NewRichEntityID(1): {
				Type:   "mention",
				UserID: NewUserID(42),
			},
		},
	}, raw)
}

func TestRichDetailsTyped(t *testing.T) {
	raw := richDetails{
		Markdown: "something",
		Entities: map[RichEntityID]richEntityDetails{
			NewRichEntityID(1): {
				Type: "mention",
				User: UserDetails{
					Nickname: MockNickname("atennop"),
				},
			},
			NewRichEntityID(2): {
				Type: "unknown",
			},
		},
	}

	typed := raw.typed()
	require.Equal(t, RichDetails{
		Markdown: "something",
		Entities: map[RichEntityID]RichEntityDetails{
			NewRichEntityID(1): RichEntityDetailsMention{
				User: UserDetails{
					Nickname: MockNickname("atennop"),
				},
			},
			NewRichEntityID(2): RichEntityDetailsUnknown{},
		},
	}, typed)
}
