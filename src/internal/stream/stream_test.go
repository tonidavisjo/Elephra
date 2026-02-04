package stream

import (
	"testing"

	"github.com/elephra/elephra/v2/src/internal/errors"
	"github.com/elephra/elephra/v2/src/internal/require"
)

func TestIsEOS(t *testing.T) {
	require.True(t, IsEOS(EOS()))
	require.False(t, errors.Is(EOS(), EOS()))
}
