package ids

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewAndValid(t *testing.T) {
	id := New()
	require.True(t, Valid(id))
	require.False(t, Valid("not-a-uuid"))
	require.NotEqual(t, New(), New())
}
