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
