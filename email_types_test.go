package sdk

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmailTypes(t *testing.T) {
	t.Run("Email", func(t *testing.T) {
		email, err := NewEmail("example@example.com")
		require.NoError(t, err)
		require.Equal(t, "example@example.com", email.Value())

		_, err = NewEmail("junk")
		require.Error(t, err)
		require.ErrorIs(t, err, ErrInvalidEmail)

		_, err = NewEmail(strings.Repeat("1", 4096))
		require.Error(t, err)
		require.ErrorIs(t, err, ErrTooLongEmail)

		data, err := json.Marshal(email)
		require.NoError(t, err)
		require.Equal(t, `"example@example.com"`, string(data))

		var loadedEmail Email
		err = json.Unmarshal(data, &loadedEmail)
		require.NoError(t, err)
		require.Equal(t, email, loadedEmail)
	})

	t.Run("EmailCode", func(t *testing.T) {
		emailCode, err := NewEmailCode("11111111")
		require.NoError(t, err)
		require.Equal(t, int64(11111111), emailCode.Value())

		_, err = NewEmailCode("junk")
		require.Error(t, err)
		require.ErrorIs(t, err, ErrInvalidEmailCode)

		_, err = NewEmailCode("junkjunk")
		require.Error(t, err)
		require.ErrorIs(t, err, ErrInvalidEmailCode)

		data, err := json.Marshal(emailCode)
		require.NoError(t, err)
		require.Equal(t, `11111111`, string(data))

		var loadedEmailCode EmailCode
		err = json.Unmarshal(data, &loadedEmailCode)
		require.NoError(t, err)
		require.Equal(t, emailCode, loadedEmailCode)
	})

	t.Run("EmailLocaleRU", func(t *testing.T) {
		require.Equal(t, "ru", EmailLocaleRU.Value())

		data, err := json.Marshal(EmailLocaleRU)
		require.NoError(t, err)
		require.Equal(t, `"ru"`, string(data))

		var loadedEmail EmailLocale
		err = json.Unmarshal(data, &loadedEmail)
		require.NoError(t, err)
		require.Equal(t, EmailLocaleRU, loadedEmail)
	})

	t.Run("EmailLocaleEN", func(t *testing.T) {
		require.Equal(t, "en", EmailLocaleEN.Value())

		data, err := json.Marshal(EmailLocaleEN)
		require.NoError(t, err)
		require.Equal(t, `"en"`, string(data))

		var loadedEmail EmailLocale
		err = json.Unmarshal(data, &loadedEmail)
		require.NoError(t, err)
		require.Equal(t, EmailLocaleEN, loadedEmail)
	})
}
