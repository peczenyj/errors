//go:build !go1.26

package errors_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/peczenyj/errors"
)

func TestAsTypeFunction(t *testing.T) {
	t.Parallel()

	t.Run("custom error should return itself", func(t *testing.T) {
		t.Parallel()

		err := &customError{}

		cerr, ok := errors.AsType[*customError](err)
		require.True(t, ok)

		assert.NotNil(t, cerr)
	})

	t.Run("custom error should return timeout error", func(t *testing.T) {
		t.Parallel()

		err := &customError{}

		type iTimeout interface {
			Timeout() bool
			error
		}

		terr, ok := errors.AsType[iTimeout](err)

		require.True(t, ok)
		require.NotNil(t, terr)
		assert.True(t, terr.Timeout())
	})

	t.Run("custom error should not return another custom error", func(t *testing.T) {
		t.Parallel()

		err := &customError{}

		cerr, ok := errors.AsType[*anotherCustomError](err)

		require.False(t, ok)
		assert.Nil(t, cerr)
	})
}
