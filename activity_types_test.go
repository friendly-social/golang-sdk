package sdk

import (
	"encoding/json"
	"strconv"
	"testing"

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

	t.Run("ActivityID_ReplaceValue", func(t *testing.T) {
		id := NewActivityID(7)
		err := json.Unmarshal([]byte(`42`), &id)
		require.NoError(t, err)
		require.Equal(t, NewActivityID(42), id)
	})

	t.Run("ActivityID_RoundTrip", func(t *testing.T) {
		for _, value := range []int64{0, 42, 9007199254740993} {
			t.Run(strconv.FormatInt(value, 10), func(t *testing.T) {
				id := NewActivityID(value)
				data, err := json.Marshal(id)
				require.NoError(t, err)

				var loadedID ActivityID
				err = json.Unmarshal(data, &loadedID)
				require.NoError(t, err)
				require.Equal(t, id, loadedID)
			})
		}
	})

	t.Run("ActivityID_NestedResponse", func(t *testing.T) {
		var response struct {
			ActivityID ActivityID `json:"activityId"`
		}
		err := json.Unmarshal([]byte(`{"activityId":42}`), &response)
		require.NoError(t, err)
		require.Equal(t, NewActivityID(42), response.ActivityID)
	})

	t.Run("ActivityID_InvalidJSON", func(t *testing.T) {
		for _, input := range []string{`"invalid"`, `"42"`, `true`, `{}`, `[]`, `1.5`, `9223372036854775808`} {
			t.Run(input, func(t *testing.T) {
				var id ActivityID
				err := json.Unmarshal([]byte(input), &id)
				require.Error(t, err)
			})
		}
	})
}
