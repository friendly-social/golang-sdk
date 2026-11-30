package sdk

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCursorID(t *testing.T) {
	cursorId := CursorID{"123"}
	data, err := json.Marshal(CursorID{"123"})
	require.NoError(t, err)
	require.Equal(t, `"123"`, string(data))

	var loadedCursorId CursorID
	err = json.Unmarshal(data, &loadedCursorId)
	require.NoError(t, err)
	require.Equal(t, cursorId, loadedCursorId)
}

func TestCursorPath(t *testing.T) {
	cursorId := &CursorID{"123"}
	path := cursorPath("/test", cursorId)
	require.Equal(t, "/test/123", path)

	path = cursorPath("/test", nil)
	require.Equal(t, "/test", path)
}
