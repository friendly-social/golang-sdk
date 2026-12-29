package sdk

import (
	"context"
	"testing"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestListCommunityPosts_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/list/1").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"nextId":"2","data":[{"type":"plain","id":3,"rich":{"markdown":"shit","entities":{"5":{"type":"mention","user":{"nickname":"tr3ble"}}}}},{"type":"deleted"}]}`)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	cursor, err := NewClient().ListCommunityPosts(context.Background(), auth, &CursorID{value: "1"})

	require.NoError(t, err)
	require.Equal(t, Cursor[CommunityPostDetailsPlain]{
		NextID: &CursorID{"2"},
		Data: []CommunityPostDetailsPlain{{
			ID: CommunityPostID{3},
			Rich: RichDetails{
				Markdown: "shit",
				Entities: map[RichEntityID]RichEntityDetails{
					{5}: RichEntityDetailsMention{
						User: UserDetails{Nickname: Nickname{"tr3ble"}},
					},
				},
			},
		},
		}}, cursor)
	require.True(t, gock.IsDone())
}

func TestListCommuniutyPosts_Falied(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/list").
		Reply(400)

	_, err := NewClient().ListCommunityPosts(context.Background(), Authorization{}, nil)
	require.Error(t, err)
	require.True(t, gock.IsDone())
}
