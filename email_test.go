package sdk

import (
	"context"
	"testing"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func TestLinkEmail_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/email/link").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		MatchHeader("X-Locale", "ru").
		JSON(`{"email":"example@example.com"}`).
		Reply(200)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().LinkEmail(context.Background(), auth, Email{"example@example.com"}, NewEmailLocale("ru"))

	require.NoError(t, err)
	require.True(t, gock.IsDone())
}

func TestLinkEmail_Taken(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/email/link").
		Reply(409)

	err := NewClient().LinkEmail(context.Background(), Authorization{}, Email{"example@example.com"}, NewEmailLocale("ru"))
	require.Error(t, err)
	require.ErrorIs(t, err, ErrEmailTaken)
	require.True(t, gock.IsDone())
}

func TestLinkEmail_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/email/link").
		Reply(400)

	err := NewClient().LinkEmail(context.Background(), Authorization{}, Email{"example@example.com"}, NewEmailLocale("ru"))
	require.Error(t, err)
	require.True(t, gock.IsDone())
}

func TestLinkEmail_NewRequestFailed(t *testing.T) {
	err := NewClient().LinkEmail(nil, Authorization{}, Email{"example@example.com"}, NewEmailLocale("ru")) // nolint:staticcheck
	require.Error(t, err)
}

func TestConfirmEmail_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/email/confirm").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		JSON(`{"code":11111111}`).
		Reply(200)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().ConfirmEmail(context.Background(), auth, EmailCode{11111111})

	require.NoError(t, err)
	require.True(t, gock.IsDone())
}

func TestConfirmEmail_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/email/confirm").
		Reply(400)

	err := NewClient().ConfirmEmail(context.Background(), Authorization{}, EmailCode{11111111})
	require.Error(t, err)
	require.True(t, gock.IsDone())
}

func TestUnlinkEmail_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/email/unlink").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200)

	auth := Authorization{ID: NewUserID(1), Token: Token{"token"}}
	err := NewClient().UnlinkEmail(context.Background(), auth)

	require.NoError(t, err)
	require.True(t, gock.IsDone())
}

func TestUnlinkEmail_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/email/unlink").
		Reply(400)

	err := NewClient().UnlinkEmail(context.Background(), Authorization{})
	require.Error(t, err)
	require.True(t, gock.IsDone())
}
