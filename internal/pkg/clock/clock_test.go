package clock

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestClocks(t *testing.T) {
	now := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	require.Equal(t, now, Fixed{T: now}.Now())
	sys := System{}.Now()
	require.False(t, sys.IsZero())

	seq := &Sequence{Times: []time.Time{now, now.Add(time.Hour)}}
	require.Equal(t, now, seq.Now())
	require.Equal(t, now.Add(time.Hour), seq.Now())
	require.Equal(t, now.Add(time.Hour), seq.Now())
	empty := &Sequence{}
	require.False(t, empty.Now().IsZero())
}
