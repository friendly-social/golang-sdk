package sdk

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)
func TestActivityTypes(t *testing.T) {
	t.Run("ActivityID", func(t *testing.T) {
		id := NewActivityID(42)
		require.Equal(t, ActivityID{value: 42}, id)
		require.Equal(t, int64(42), id.Value())

		data, err := json.Marshal(id)
		require.NoError(t, err)
		require.Equal(t, `42`, string(data))

		var loadedID ActivityID
		err = json.Unmarshal(data, &loadedID)
		require.NoError(t, err)
		require.Equal(t, id, loadedID)
	})

	t.Run("ActivityDetails", func(t *testing.T) {
		common := activityDetailsCommon{
			ID:      NewActivityID(42),
			Instant: time.UnixMicro(42),
			IsRead:  true,
		}

		require.Equal(t, NewActivityID(42), common.GetID())
		require.Equal(t, time.UnixMicro(42), common.GetInstant())
		require.Equal(t, true, common.GetIsRead())
	})
}

func TestActivityUnreadsTyped(t *testing.T) {
	cases := []struct {
		raw   activityUnreads
		typed ActivityUnreads
	}{{
		raw:   activityUnreads{Type: "none"},
		typed: ActivityUnreadsNone{},
	}, {
		raw: activityUnreads{
			Type:       "some",
			ActivityID: NewActivityID(1),
		},
		typed: ActivityUnreadsSome{ActivityID: NewActivityID(1)},
	}}

	for _, i := range cases {
		require.Equal(t, i.typed, i.raw.typed())
	}
}

func TestActivityDetailsTyped(t *testing.T) {
	cases := []struct {
		raw   activityDetails
		typed ActivityDetails
	}{{
		raw: activityDetails{
			Type: "new_reply",
			Post: communityPostDetails{
				Type: "plain",
				Rich: richDetails{
					Entities: map[RichEntityID]richEntityDetails{
						NewRichEntityID(1): {
							Type: "mention",
							User: UserDetails{
								Nickname: MockNickname("atennop"),
							},
						},
					},
				},
			},
		},
		typed: ActivityDetailsNewReply{
			Post: CommunityPostDetailsPlain{
				Rich: RichDetails{
					Entities: map[RichEntityID]RichEntityDetails{
						NewRichEntityID(1): RichEntityDetailsMention{
							User: UserDetails{
								Nickname: MockNickname("atennop"),
							},
						},
					},
				},
			},
		},
	}, {
		raw: activityDetails{
			Type:              "indirect_replies",
			Post:              communityPostDetails{Type: "deleted"},
			CommonDenominator: communityPostDetails{Type: "deleted"},
		},
		typed: ActivityDetailsIndirectReplies{
			Post:              CommunityPostDetailsDeleted{},
			CommonDenominator: CommunityPostDetailsDeleted{},
		},
	}, {
		raw: activityDetails{
			Type:     "new_request",
			IsMutual: true,
		},
		typed: ActivityDetailsNewRequest{
			IsMutual: true,
		},
	}, {
		raw: activityDetails{
			Type: "mention",
			Post: communityPostDetails{Type: "deleted"},
		},
		typed: ActivityDetailsMention{
			Post: CommunityPostDetailsDeleted{},
		},
	}, {
		raw: activityDetails{
			Type: "shit",
		},
		typed: ActivityDetailsUnknown{},
	}}

	for _, i := range cases {
		require.Equal(t, i.typed, i.raw.typed())
	}
}
